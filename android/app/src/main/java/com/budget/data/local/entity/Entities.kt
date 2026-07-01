package com.budget.data.local.entity

import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(tableName = "budget_config")
data class BudgetConfigEntity(
    @PrimaryKey val id: Int = 1,
    val configJson: String,
    val lastSyncedAt: Long = 0,
)

@Entity(tableName = "transactions")
data class TransactionEntity(
    @PrimaryKey val id: String,
    val date: String,
    val type: String,
    val amount: Double,
    val sourceAccount: String? = null,
    val destAccount: String? = null,
    val envelope: String? = null,
    val description: String? = null,
    val notes: String? = null,
    val paydayDepositsJson: String? = null,
    val accountsJson: String = "{}",
    val envelopesJson: String = "{}",
    val lastSyncedAt: Long = 0,
    val isPending: Boolean = false,
)

@Entity(tableName = "pending_ops")
data class PendingOpEntity(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val createdAt: Long,
    val operation: String,
    val payloadJson: String,
    val retryCount: Int = 0,
    val lastError: String? = null,
)
