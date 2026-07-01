package com.budget.data.sync

import android.util.Log
import com.budget.data.local.dao.PendingOpDao
import com.budget.data.local.entity.PendingOpEntity
import com.budget.data.remote.BudgetApi
import com.budget.data.remote.dto.DepositRequest
import com.budget.data.remote.dto.EnvelopeTransferRequest
import com.budget.data.remote.dto.PaydayRequest
import com.budget.data.remote.dto.RollbackRequest
import com.budget.data.remote.dto.SpendRequest
import com.budget.data.remote.dto.TransferRequest
import kotlinx.serialization.json.Json
import retrofit2.HttpException
import javax.inject.Inject
import javax.inject.Singleton

private const val TAG = "PendingOpExecutor"

@Singleton
class PendingOpExecutor @Inject constructor(
    private val api: BudgetApi,
    private val pendingOpDao: PendingOpDao,
    private val json: Json,
) {
    suspend fun drainQueue(): Boolean {
        val ops = pendingOpDao.getAll()
        for (op in ops) {
            if (!executeOp(op)) return false
        }
        return true
    }

    private suspend fun executeOp(op: PendingOpEntity): Boolean {
        return try {
            dispatchOp(op)
            pendingOpDao.delete(op.id)
            true
        } catch (e: HttpException) {
            pendingOpDao.recordError(op.id, "HTTP ${e.code()}: ${e.message()}")
            false
        } catch (e: Exception) {
            pendingOpDao.recordError(op.id, e.message ?: "Unknown error")
            false
        }
    }

    private suspend fun dispatchOp(op: PendingOpEntity) {
        when (op.operation) {
            "PAYDAY" -> api.payday(json.decodeFromString<PaydayRequest>(op.payloadJson))
            "TRANSFER" -> api.transfer(json.decodeFromString<TransferRequest>(op.payloadJson))
            "SPEND" -> api.spend(json.decodeFromString<SpendRequest>(op.payloadJson))
            "DEPOSIT" -> api.deposit(json.decodeFromString<DepositRequest>(op.payloadJson))
            "ENVELOPE_TRANSFER" -> api.envelopeTransfer(json.decodeFromString<EnvelopeTransferRequest>(op.payloadJson))
            "ROLLBACK" -> api.rollback(json.decodeFromString<RollbackRequest>(op.payloadJson))
            else -> Log.w(TAG, "Unknown operation type: ${op.operation}")
        }
    }
}
