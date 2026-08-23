package com.budget.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class BudgetItemDto(
    val name: String,
    val balance: Double,
    val recommendedMaximum: Double = 0.0,
)

@Serializable
data class PaydayDto(
    val name: String,
    val type: String = "fixed",
    val accounts: Map<String, Double> = emptyMap(),
    val envelopes: Map<String, Double> = emptyMap(),
    val accountRemainderTarget: String? = null,
    val envelopeRemainderTarget: String? = null,
)

@Serializable
data class BudgetConfigDto(
    val name: String = "",
    @SerialName("csv_upload_url") val csvUploadUrl: String = "",
    val accounts: List<BudgetItemDto> = emptyList(),
    val envelopes: List<BudgetItemDto> = emptyList(),
    val paydays: List<PaydayDto> = emptyList(),
    val accountOrder: List<String> = emptyList(),
    val envelopeOrder: List<String> = emptyList(),
)

@Serializable
data class TransactionDto(
    val id: String,
    val date: String,
    val type: String,
    val amount: Double,
    val sourceAccount: String? = null,
    val destAccount: String? = null,
    val envelope: String? = null,
    val description: String? = null,
    val notes: String? = null,
    val paydayDeposits: Map<String, Double>? = null,
    val accounts: Map<String, Double> = emptyMap(),
    val envelopes: Map<String, Double> = emptyMap(),
)

@Serializable
data class PaydayRequest(val name: String, val amount: Double? = null)

@Serializable
data class TransferRequest(
    val source: String,
    val destination: String,
    val amount: Double,
    val notes: String = "",
)

@Serializable
data class SpendRequest(
    val envelope: String,
    val amount: Double,
    val notes: String = "",
)

@Serializable
data class DepositRequest(
    val toAccount: String,
    val toEnvelope: String,
    val amount: Double,
    val notes: String = "",
)

@Serializable
data class EnvelopeTransferRequest(
    val source: String,
    val destination: String,
    val amount: Double,
    val notes: String = "",
)

@Serializable
data class RollbackRequest(@SerialName("transaction_id") val transactionId: String)
