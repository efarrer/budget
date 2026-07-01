package com.budget.data.sync

import android.util.Log
import com.budget.data.local.dao.BudgetConfigDao
import com.budget.data.local.dao.TransactionDao
import com.budget.data.local.entity.BudgetConfigEntity
import com.budget.data.local.entity.TransactionEntity
import com.budget.data.remote.BudgetApi
import com.budget.data.remote.dto.BudgetConfigDto
import com.budget.data.settings.UserPreferences
import com.budget.domain.model.ConnectionState
import com.budget.domain.model.SyncState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException
import java.util.concurrent.TimeUnit
import javax.inject.Inject
import javax.inject.Singleton

private const val TAG = "SyncManager"
private const val PROBE_TIMEOUT_MS = 2000L
private val mapStringDoubleSerializer = MapSerializer(String.serializer(), Double.serializer())

@Singleton
class SyncManager @Inject constructor(
    private val api: BudgetApi,
    private val prefs: UserPreferences,
    private val pendingOpExecutor: PendingOpExecutor,
    private val budgetConfigDao: BudgetConfigDao,
    private val transactionDao: TransactionDao,
    private val json: Json,
) {
    private val _syncState = MutableStateFlow<SyncState>(SyncState.Idle)
    val syncState: StateFlow<SyncState> = _syncState.asStateFlow()

    private val _connectionState = MutableStateFlow<ConnectionState>(ConnectionState.Offline)
    val connectionState: StateFlow<ConnectionState> = _connectionState.asStateFlow()

    private val probeClient = OkHttpClient.Builder()
        .connectTimeout(PROBE_TIMEOUT_MS, TimeUnit.MILLISECONDS)
        .readTimeout(PROBE_TIMEOUT_MS, TimeUnit.MILLISECONDS)
        .build()

    suspend fun sync(): Boolean {
        _syncState.value = SyncState.Syncing

        val serverUrl = prefs.serverUrl.first().trimEnd('/')
        if (serverUrl.isBlank() || !probe("$serverUrl/api/budget")) {
            _connectionState.value = ConnectionState.Offline
            _syncState.value = SyncState.Error("Server unreachable")
            return false
        }

        _connectionState.value = ConnectionState.Connected
        prefs.setActiveUrl(serverUrl)

        val pushOk = pendingOpExecutor.drainQueue()
        if (!pushOk) {
            _syncState.value = SyncState.Error("Sync failed — will retry")
            return false
        }

        return try {
            pullAll()
            _syncState.value = SyncState.Success(System.currentTimeMillis())
            true
        } catch (e: Exception) {
            Log.e(TAG, "Pull failed", e)
            _syncState.value = SyncState.Error(e.message ?: "Unknown error")
            false
        }
    }

    private suspend fun probe(url: String): Boolean = withContext(Dispatchers.IO) {
        try {
            val request = Request.Builder().url(url).head().build()
            val response = probeClient.newCall(request).execute()
            response.close()
            response.isSuccessful || response.code == 405
        } catch (_: IOException) {
            try {
                val request = Request.Builder().url(url).get().build()
                val response = probeClient.newCall(request).execute()
                response.close()
                response.isSuccessful
            } catch (_: IOException) {
                false
            }
        }
    }

    private suspend fun pullAll() {
        val now = System.currentTimeMillis()

        val budgetDto = api.getBudget()
        budgetConfigDao.upsert(
            BudgetConfigEntity(
                id = 1,
                configJson = json.encodeToString(BudgetConfigDto.serializer(), budgetDto),
                lastSyncedAt = now,
            )
        )

        val transactions = api.getTransactions()
        transactionDao.deleteAll()
        transactionDao.upsertAll(
            transactions.map { dto ->
                TransactionEntity(
                    id = dto.id,
                    date = dto.date,
                    type = dto.type,
                    amount = dto.amount,
                    sourceAccount = dto.sourceAccount,
                    destAccount = dto.destAccount,
                    envelope = dto.envelope,
                    description = dto.description,
                    notes = dto.notes,
                    paydayDepositsJson = dto.paydayDeposits?.let { json.encodeToString(mapStringDoubleSerializer, it) },
                    accountsJson = json.encodeToString(mapStringDoubleSerializer, dto.accounts),
                    envelopesJson = json.encodeToString(mapStringDoubleSerializer, dto.envelopes),
                    lastSyncedAt = now,
                )
            }
        )
    }
}
