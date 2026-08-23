package com.budget.domain.model

data class BudgetConfig(
    val name: String = "",
    val csvUploadUrl: String = "",
    val accounts: List<BudgetItem> = emptyList(),
    val envelopes: List<BudgetItem> = emptyList(),
    val paydays: List<Payday> = emptyList(),
    val accountOrder: List<String> = emptyList(),
    val envelopeOrder: List<String> = emptyList(),
)

data class BudgetItem(
    val name: String,
    val balance: Double,
    val recommendedMaximum: Double = 0.0,
)

enum class PaydayType { FIXED, PERCENTAGE }

data class Payday(
    val name: String,
    val type: PaydayType = PaydayType.FIXED,
    val accounts: Map<String, Double>,
    val envelopes: Map<String, Double>,
    val accountRemainderTarget: String? = null,
    val envelopeRemainderTarget: String? = null,
)

data class Transaction(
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
    val isPending: Boolean = false,
)

sealed class SyncState {
    object Idle : SyncState()
    object Syncing : SyncState()
    data class Success(val timestamp: Long) : SyncState()
    data class Error(val message: String) : SyncState()
}

sealed class ConnectionState {
    object Offline : ConnectionState()
    object Connected : ConnectionState()
}
