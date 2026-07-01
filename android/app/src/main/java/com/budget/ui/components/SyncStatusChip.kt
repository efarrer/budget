package com.budget.ui.components

import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.CloudOff
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.Sync
import androidx.compose.material3.AssistChip
import androidx.compose.material3.AssistChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import com.budget.domain.model.ConnectionState
import com.budget.domain.model.SyncState
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

@Composable
fun SyncStatusChip(
    syncState: SyncState,
    connectionState: ConnectionState,
    onSyncClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val (icon, label, color) = when {
        syncState is SyncState.Syncing ->
            Triple(Icons.Default.Sync, "Syncing…", MaterialTheme.colorScheme.primary)
        connectionState is ConnectionState.Offline ->
            Triple(Icons.Default.CloudOff, "Offline", Color(0xFF9E9E9E))
        syncState is SyncState.Error ->
            Triple(Icons.Default.Error, "Sync error", Color(0xFFE53935))
        syncState is SyncState.Success -> {
            val time = SimpleDateFormat("h:mm a", Locale.getDefault()).format(Date(syncState.timestamp))
            Triple(Icons.Default.CheckCircle, "Synced $time", Color(0xFF43A047))
        }
        else -> Triple(Icons.Default.Sync, "Tap to sync", MaterialTheme.colorScheme.primary)
    }

    AssistChip(
        onClick = onSyncClick,
        label = {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(icon, contentDescription = null, modifier = Modifier.size(16.dp), tint = color)
                Spacer(Modifier.width(4.dp))
                Text(label, style = MaterialTheme.typography.labelMedium)
            }
        },
        modifier = modifier,
    )
}
