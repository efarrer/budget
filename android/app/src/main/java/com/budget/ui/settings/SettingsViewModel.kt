package com.budget.ui.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.work.Constraints
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import com.budget.data.settings.UserPreferences
import com.budget.data.sync.SyncManager
import com.budget.data.sync.SyncWorker
import com.budget.domain.model.ConnectionState
import com.budget.domain.model.SyncState
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class SettingsUiState(
    val serverUrl: String = "",
    val syncState: SyncState = SyncState.Idle,
    val connectionState: ConnectionState = ConnectionState.Offline,
    val isTesting: Boolean = false,
    val testResult: String? = null,
)

@HiltViewModel
class SettingsViewModel @Inject constructor(
    private val prefs: UserPreferences,
    private val syncManager: SyncManager,
    private val workManager: WorkManager,
) : ViewModel() {

    private val _extra = MutableStateFlow(Pair(false, null as String?))

    val uiState = combine(
        prefs.serverUrl,
        syncManager.syncState,
        syncManager.connectionState,
        _extra,
    ) { url, syncState, connectionState, (isTesting, testResult) ->
        SettingsUiState(
            serverUrl = url,
            syncState = syncState,
            connectionState = connectionState,
            isTesting = isTesting,
            testResult = testResult,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), SettingsUiState())

    fun saveServerUrl(url: String) {
        viewModelScope.launch { prefs.setServerUrl(url) }
    }

    fun testConnection(url: String) {
        viewModelScope.launch {
            _extra.update { Pair(true, null) }
            val trimmed = url.trimEnd('/')
            val result = try {
                prefs.setServerUrl(trimmed)
                val ok = syncManager.sync()
                if (ok) "Connected successfully" else "Connection failed"
            } catch (e: Exception) {
                "Error: ${e.message}"
            }
            _extra.update { Pair(false, result) }
        }
    }

    fun syncNow() {
        val request = OneTimeWorkRequestBuilder<SyncWorker>()
            .setConstraints(Constraints(requiredNetworkType = NetworkType.CONNECTED))
            .build()
        workManager.enqueue(request)
    }
}
