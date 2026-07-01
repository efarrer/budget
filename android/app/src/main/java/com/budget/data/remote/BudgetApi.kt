package com.budget.data.remote

import com.budget.data.remote.dto.BudgetConfigDto
import com.budget.data.remote.dto.DepositRequest
import com.budget.data.remote.dto.EnvelopeTransferRequest
import com.budget.data.remote.dto.PaydayRequest
import com.budget.data.remote.dto.RollbackRequest
import com.budget.data.remote.dto.SpendRequest
import com.budget.data.remote.dto.TransactionDto
import com.budget.data.remote.dto.TransferRequest
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST

interface BudgetApi {
    @GET("/api/budget")
    suspend fun getBudget(): BudgetConfigDto

    @GET("/api/transactions")
    suspend fun getTransactions(): List<TransactionDto>

    @POST("/api/payday")
    suspend fun payday(@Body request: PaydayRequest)

    @POST("/api/transfer")
    suspend fun transfer(@Body request: TransferRequest)

    @POST("/api/spend")
    suspend fun spend(@Body request: SpendRequest)

    @POST("/api/deposit")
    suspend fun deposit(@Body request: DepositRequest)

    @POST("/api/envelope-transfer")
    suspend fun envelopeTransfer(@Body request: EnvelopeTransferRequest)

    @POST("/api/rollback")
    suspend fun rollback(@Body request: RollbackRequest)
}
