package com.budget.data.local

import androidx.room.Database
import androidx.room.RoomDatabase
import com.budget.data.local.dao.BudgetConfigDao
import com.budget.data.local.dao.PendingOpDao
import com.budget.data.local.dao.TransactionDao
import com.budget.data.local.entity.BudgetConfigEntity
import com.budget.data.local.entity.PendingOpEntity
import com.budget.data.local.entity.TransactionEntity

@Database(
    entities = [
        BudgetConfigEntity::class,
        TransactionEntity::class,
        PendingOpEntity::class,
    ],
    version = 2,
    exportSchema = false,
)
abstract class BudgetDatabase : RoomDatabase() {
    abstract fun budgetConfigDao(): BudgetConfigDao
    abstract fun transactionDao(): TransactionDao
    abstract fun pendingOpDao(): PendingOpDao
}
