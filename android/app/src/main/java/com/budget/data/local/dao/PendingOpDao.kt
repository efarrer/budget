package com.budget.data.local.dao

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.Query
import com.budget.data.local.entity.PendingOpEntity
import kotlinx.coroutines.flow.Flow

@Dao
interface PendingOpDao {
    @Query("SELECT * FROM pending_ops ORDER BY createdAt ASC")
    suspend fun getAll(): List<PendingOpEntity>

    @Query("SELECT COUNT(*) FROM pending_ops")
    fun observeCount(): Flow<Int>

    @Insert
    suspend fun insert(op: PendingOpEntity)

    @Query("DELETE FROM pending_ops WHERE id = :id")
    suspend fun delete(id: Long)

    @Query("UPDATE pending_ops SET retryCount = retryCount + 1, lastError = :error WHERE id = :id")
    suspend fun recordError(id: Long, error: String)
}
