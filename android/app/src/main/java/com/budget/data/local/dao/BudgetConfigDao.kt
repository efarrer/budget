package com.budget.data.local.dao

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import com.budget.data.local.entity.BudgetConfigEntity
import kotlinx.coroutines.flow.Flow

@Dao
interface BudgetConfigDao {
    @Query("SELECT * FROM budget_config WHERE id = 1")
    fun observe(): Flow<BudgetConfigEntity?>

    @Query("SELECT * FROM budget_config WHERE id = 1")
    suspend fun get(): BudgetConfigEntity?

    @Upsert
    suspend fun upsert(config: BudgetConfigEntity)
}
