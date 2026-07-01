package com.budget.data.sync

import android.content.Context
import androidx.hilt.work.HiltWorker
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import dagger.assisted.Assisted
import dagger.assisted.AssistedInject

@HiltWorker
class SyncWorker @AssistedInject constructor(
    @Assisted context: Context,
    @Assisted params: WorkerParameters,
    private val syncManager: SyncManager,
) : CoroutineWorker(context, params) {

    override suspend fun doWork(): Result {
        val success = syncManager.sync()
        return if (success) Result.success() else Result.retry()
    }

    companion object {
        const val WORK_NAME_PERIODIC = "budget_sync_periodic"
        const val WORK_NAME_IMMEDIATE = "budget_sync_immediate"
    }
}
