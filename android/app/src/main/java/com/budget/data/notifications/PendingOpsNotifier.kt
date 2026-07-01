package com.budget.data.notifications

import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import com.budget.MainActivity
import com.budget.R
import com.budget.data.local.dao.PendingOpDao
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import javax.inject.Inject
import javax.inject.Singleton

const val SYNC_CHANNEL_ID = "sync_pending"
private const val SYNC_NOTIFICATION_ID = 1001

@Singleton
class PendingOpsNotifier @Inject constructor(
    @ApplicationContext private val context: Context,
    private val pendingOpDao: PendingOpDao,
) {
    private val nm = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager

    fun start(scope: CoroutineScope) {
        scope.launch {
            pendingOpDao.observeCount()
                .distinctUntilChanged()
                .collect { count ->
                    if (count > 0) postNotification(count) else nm.cancel(SYNC_NOTIFICATION_ID)
                }
        }
    }

    private fun postNotification(count: Int) {
        val intent = Intent(context, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP
        }
        val pi = PendingIntent.getActivity(
            context, 0, intent,
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )

        val text = "$count change${if (count != 1) "s" else ""} waiting to sync with server"
        val notification = NotificationCompat.Builder(context, SYNC_CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_sync)
            .setContentTitle("Pending sync")
            .setContentText(text)
            .setNumber(count)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .setOngoing(true)
            .setSilent(true)
            .setContentIntent(pi)
            .build()

        nm.notify(SYNC_NOTIFICATION_ID, notification)
    }
}
