package com.budget.data.settings

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.runBlocking
import javax.inject.Inject
import javax.inject.Singleton

private val Context.dataStore: DataStore<Preferences> by preferencesDataStore(name = "budget_prefs")

@Singleton
class UserPreferences @Inject constructor(
    @ApplicationContext private val context: Context
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    private val serverUrlKey = stringPreferencesKey("server_url")
    private val activeUrlKey = stringPreferencesKey("active_url")

    val serverUrl: Flow<String> = context.dataStore.data.map { it[serverUrlKey] ?: "" }

    // Kept as StateFlow so the OkHttp interceptor can read it synchronously via .value
    val activeUrl = context.dataStore.data
        .map { it[activeUrlKey] ?: "" }
        .stateIn(scope, SharingStarted.Eagerly, "")

    suspend fun setServerUrl(url: String) {
        val trimmed = url.trimEnd('/')
        context.dataStore.edit {
            it[serverUrlKey] = trimmed
            it[activeUrlKey] = trimmed
        }
    }

    suspend fun setActiveUrl(url: String) {
        context.dataStore.edit { it[activeUrlKey] = url.trimEnd('/') }
    }

    fun readServerUrlBlocking(): String = runBlocking { serverUrl.first() }
}
