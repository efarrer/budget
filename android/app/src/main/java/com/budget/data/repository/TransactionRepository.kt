package com.budget.data.repository

import com.budget.data.local.dao.TransactionDao
import com.budget.data.local.entity.TransactionEntity
import com.budget.domain.model.Transaction
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.serialization.json.Json
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class TransactionRepository @Inject constructor(
    private val transactionDao: TransactionDao,
    private val json: Json,
) {
    fun observeAll(): Flow<List<Transaction>> =
        transactionDao.observeAll().map { entities -> entities.map { it.toDomain() } }

    private fun TransactionEntity.toDomain(): Transaction {
        val paydayDeposits = paydayDepositsJson?.let {
            json.decodeFromString<Map<String, Double>>(it)
        }
        return Transaction(
            id = id,
            date = date,
            type = type,
            amount = amount,
            sourceAccount = sourceAccount,
            destAccount = destAccount,
            envelope = envelope,
            description = description,
            notes = notes,
            paydayDeposits = paydayDeposits,
            accounts = json.decodeFromString(accountsJson),
            envelopes = json.decodeFromString(envelopesJson),
            isPending = isPending,
        )
    }
}
