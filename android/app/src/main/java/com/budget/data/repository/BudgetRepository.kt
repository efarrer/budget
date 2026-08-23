package com.budget.data.repository

import com.budget.data.local.dao.BudgetConfigDao
import com.budget.data.local.dao.PendingOpDao
import com.budget.data.local.dao.TransactionDao
import com.budget.data.local.entity.BudgetConfigEntity
import com.budget.data.local.entity.PendingOpEntity
import com.budget.data.local.entity.TransactionEntity
import com.budget.data.remote.dto.BudgetConfigDto
import com.budget.data.remote.dto.DepositRequest
import com.budget.data.remote.dto.EnvelopeTransferRequest
import com.budget.data.remote.dto.PaydayDto
import com.budget.data.remote.dto.PaydayRequest
import com.budget.data.remote.dto.RollbackRequest
import com.budget.data.remote.dto.SpendRequest
import com.budget.data.remote.dto.TransferRequest
import com.budget.domain.model.BudgetConfig
import com.budget.domain.model.BudgetItem
import com.budget.domain.model.Payday
import com.budget.domain.model.PaydayType
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json
import java.time.Instant
import java.time.format.DateTimeFormatter
import java.util.UUID
import javax.inject.Inject
import javax.inject.Singleton

private val mapStringDoubleSerializer = MapSerializer(String.serializer(), Double.serializer())

@Singleton
class BudgetRepository @Inject constructor(
    private val budgetConfigDao: BudgetConfigDao,
    private val transactionDao: TransactionDao,
    private val pendingOpDao: PendingOpDao,
    private val json: Json,
) {
    fun observeBudgetConfig(): Flow<BudgetConfig?> =
        budgetConfigDao.observe().map { entity ->
            entity?.let {
                val dto = json.decodeFromString(BudgetConfigDto.serializer(), it.configJson)
                dto.toDomain()
            }
        }

    suspend fun recordPayday(name: String, amount: Double? = null) {
        enqueue("PAYDAY", json.encodeToString(PaydayRequest.serializer(), PaydayRequest(name, amount)))
        applyLocalChange("PAYDAY", source = name, amount = amount ?: 0.0)
    }

    suspend fun recordTransfer(source: String, destination: String, amount: Double, notes: String) {
        enqueue("TRANSFER", json.encodeToString(TransferRequest.serializer(), TransferRequest(source, destination, amount, notes)))
        applyLocalChange("TRANSFER", source, destination, amount, notes)
    }

    suspend fun recordSpend(envelope: String, amount: Double, notes: String) {
        enqueue("SPEND", json.encodeToString(SpendRequest.serializer(), SpendRequest(envelope, amount, notes)))
        applyLocalChange("SPEND", envelope = envelope, amount = amount, notes = notes)
    }

    suspend fun recordDeposit(toAccount: String, toEnvelope: String, amount: Double, notes: String) {
        enqueue("DEPOSIT", json.encodeToString(DepositRequest.serializer(), DepositRequest(toAccount, toEnvelope, amount, notes)))
        applyLocalChange("DEPOSIT", source = toAccount, destination = toEnvelope, amount = amount, notes = notes)
    }

    suspend fun recordEnvelopeTransfer(source: String, destination: String, amount: Double, notes: String) {
        enqueue("ENVELOPE_TRANSFER", json.encodeToString(EnvelopeTransferRequest.serializer(), EnvelopeTransferRequest(source, destination, amount, notes)))
        applyLocalChange("ENVELOPE_TRANSFER", source, destination, amount, notes)
    }

    suspend fun recordRollback(transactionId: String) {
        // Rollback is not applied locally — too risky with pending ops in flight.
        // It queues and syncs to the server, which then returns authoritative state.
        enqueue("ROLLBACK", json.encodeToString(RollbackRequest.serializer(), RollbackRequest(transactionId)))
    }

    private suspend fun enqueue(operation: String, payloadJson: String) {
        pendingOpDao.insert(
            PendingOpEntity(
                createdAt = System.currentTimeMillis(),
                operation = operation,
                payloadJson = payloadJson,
            )
        )
    }

    private suspend fun applyLocalChange(
        operation: String,
        source: String = "",
        destination: String = "",
        amount: Double = 0.0,
        notes: String = "",
        envelope: String = "",
    ) {
        val configEntity = budgetConfigDao.get() ?: return
        val dto = json.decodeFromString(BudgetConfigDto.serializer(), configEntity.configJson)

        // Capture pre-change balance snapshot (mirrors what the server stores per transaction)
        val accountsSnapshot = dto.accounts.associate { it.name to it.balance }
        val envelopesSnapshot = dto.envelopes.associate { it.name to it.balance }

        val now = System.currentTimeMillis()
        val isoNow = DateTimeFormatter.ISO_INSTANT.format(Instant.ofEpochMilli(now))
        val localId = "pending-${UUID.randomUUID()}"

        val (updatedDto, txType, txDescription, txAmount) = when (operation) {
            "PAYDAY" -> {
                val payday = dto.paydays.firstOrNull { it.name == source } ?: return
                if (payday.type.equals("percentage", ignoreCase = true)) {
                    val accountDeltas = allocatePaydayPool(payday.accounts, payday.accountRemainderTarget, amount)
                    val envelopeDeltas = allocatePaydayPool(payday.envelopes, payday.envelopeRemainderTarget, amount)
                    val newAccounts = dto.accounts.map { acc ->
                        acc.copy(balance = acc.balance + (accountDeltas[acc.name] ?: 0.0))
                    }
                    val newEnvelopes = dto.envelopes.map { env ->
                        env.copy(balance = env.balance + (envelopeDeltas[env.name] ?: 0.0))
                    }
                    Quad(
                        dto.copy(accounts = newAccounts, envelopes = newEnvelopes),
                        "Payday",
                        "$source deposit",
                        amount,
                    )
                } else {
                    var totalAccount = 0.0
                    var totalEnvelope = 0.0
                    val newAccounts = dto.accounts.map { acc ->
                        val deposit = payday.accounts[acc.name] ?: 0.0
                        totalAccount += deposit
                        acc.copy(balance = acc.balance + deposit)
                    }
                    val newEnvelopes = dto.envelopes.map { env ->
                        val deposit = payday.envelopes[env.name] ?: 0.0
                        totalEnvelope += deposit
                        env.copy(balance = env.balance + deposit)
                    }
                    val total = maxOf(totalAccount, totalEnvelope)
                    Quad(
                        dto.copy(accounts = newAccounts, envelopes = newEnvelopes),
                        "Payday",
                        "$source deposit",
                        total,
                    )
                }
            }
            "TRANSFER" -> {
                val newAccounts = dto.accounts.map { acc ->
                    when (acc.name) {
                        source -> acc.copy(balance = acc.balance - amount)
                        destination -> acc.copy(balance = acc.balance + amount)
                        else -> acc
                    }
                }
                Quad(
                    dto.copy(accounts = newAccounts),
                    "Transfer",
                    "Transfer from $source to $destination",
                    amount,
                )
            }
            "SPEND" -> {
                val newAccounts = dto.accounts.map { acc ->
                    if (acc.name == "Checking") acc.copy(balance = acc.balance - amount) else acc
                }
                val newEnvelopes = dto.envelopes.map { env ->
                    if (env.name == envelope) env.copy(balance = env.balance - amount) else env
                }
                Quad(
                    dto.copy(accounts = newAccounts, envelopes = newEnvelopes),
                    "Spending",
                    "Spent ${String.format("%.2f", amount)} from $envelope envelope",
                    amount,
                )
            }
            "DEPOSIT" -> {
                // source = toAccount, destination = toEnvelope
                val newAccounts = dto.accounts.map { acc ->
                    if (acc.name == source) acc.copy(balance = acc.balance + amount) else acc
                }
                val newEnvelopes = dto.envelopes.map { env ->
                    if (env.name == destination) env.copy(balance = env.balance + amount) else env
                }
                Quad(
                    dto.copy(accounts = newAccounts, envelopes = newEnvelopes),
                    "Deposit",
                    "Deposit: ${String.format("%.2f", amount)} to $source and $destination envelope",
                    amount,
                )
            }
            "ENVELOPE_TRANSFER" -> {
                val newEnvelopes = dto.envelopes.map { env ->
                    when (env.name) {
                        source -> env.copy(balance = env.balance - amount)
                        destination -> env.copy(balance = env.balance + amount)
                        else -> env
                    }
                }
                Quad(
                    dto.copy(envelopes = newEnvelopes),
                    "Envelope Transfer",
                    "Transfer from $source to $destination",
                    amount,
                )
            }
            else -> return
        }

        budgetConfigDao.upsert(
            BudgetConfigEntity(
                id = 1,
                configJson = json.encodeToString(BudgetConfigDto.serializer(), updatedDto),
                lastSyncedAt = configEntity.lastSyncedAt,
            )
        )

        transactionDao.upsert(
            TransactionEntity(
                id = localId,
                date = isoNow,
                type = txType,
                amount = txAmount,
                sourceAccount = if (operation == "TRANSFER") source else if (operation == "SPEND") "Checking" else null,
                destAccount = if (operation == "TRANSFER") destination else if (operation == "DEPOSIT") source else null,
                envelope = if (operation == "SPEND") envelope else if (operation == "DEPOSIT") destination else null,
                description = txDescription,
                notes = notes.ifBlank { null },
                accountsJson = json.encodeToString(mapStringDoubleSerializer, accountsSnapshot),
                envelopesJson = json.encodeToString(mapStringDoubleSerializer, envelopesSnapshot),
                isPending = true,
            )
        )
    }
}

private data class Quad<A, B, C, D>(val first: A, val second: B, val third: C, val fourth: D)

private fun BudgetConfigDto.toDomain() = BudgetConfig(
    name = name,
    csvUploadUrl = csvUploadUrl,
    accounts = accounts.map { BudgetItem(it.name, it.balance, it.recommendedMaximum) },
    envelopes = envelopes.map { BudgetItem(it.name, it.balance, it.recommendedMaximum) },
    paydays = paydays.map { it.toDomain() },
    accountOrder = accountOrder,
    envelopeOrder = envelopeOrder,
)

private fun PaydayDto.toDomain() = Payday(
    name = name,
    type = if (type.equals("percentage", ignoreCase = true)) PaydayType.PERCENTAGE else PaydayType.FIXED,
    accounts = accounts,
    envelopes = envelopes,
    accountRemainderTarget = accountRemainderTarget,
    envelopeRemainderTarget = envelopeRemainderTarget,
)

/**
 * Floors each entry's share of [amount] to whole cents, then routes the total flooring
 * remainder into [remainderTarget]. Mirrors the server's `computePaydayAllocations`
 * (cmd/budget/main.go) exactly, including treating an all-zero pool as unused so a
 * preset that only funds the other pool doesn't misallocate the full amount here.
 */
private fun allocatePaydayPool(pool: Map<String, Double>, remainderTarget: String?, amount: Double): Map<String, Double> {
    if (pool.values.all { it == 0.0 }) return emptyMap()

    val amountCents = Math.round(amount * 100.0)
    val cents = pool.mapValues { (_, pct) -> kotlin.math.floor(pct / 100.0 * amountCents).toLong() }.toMutableMap()
    val remainderCents = amountCents - cents.values.sum()
    if (remainderCents != 0L && remainderTarget != null) {
        cents[remainderTarget] = (cents[remainderTarget] ?: 0L) + remainderCents
    }
    return cents.mapValues { it.value / 100.0 }
}
