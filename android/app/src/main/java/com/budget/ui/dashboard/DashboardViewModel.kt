package com.budget.ui.dashboard

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.work.Constraints
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import com.budget.data.repository.BudgetRepository
import com.budget.data.sync.SyncManager
import com.budget.data.sync.SyncWorker
import com.budget.domain.model.BudgetConfig
import com.budget.domain.model.ConnectionState
import com.budget.domain.model.Payday
import com.budget.domain.model.PaydayType
import com.budget.domain.model.SyncState
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import javax.inject.Inject

data class DashboardUiState(
    val budget: BudgetConfig? = null,
    val syncState: SyncState = SyncState.Idle,
    val connectionState: ConnectionState = ConnectionState.Offline,
    val isLoading: Boolean = true,
    val errorMessage: String? = null,
)

sealed class DashboardDialog {
    object None : DashboardDialog()
    data class AccountTransfer(val fromAccount: String) : DashboardDialog()
    object Deposit : DashboardDialog()
    object EnvelopeTransfer : DashboardDialog()
    data class Spend(val envelope: String) : DashboardDialog()
    data class PaydayConfirm(val name: String) : DashboardDialog()
    data class PaydayAmount(val name: String) : DashboardDialog()
}

@HiltViewModel
class DashboardViewModel @Inject constructor(
    private val budgetRepository: BudgetRepository,
    private val syncManager: SyncManager,
    private val workManager: WorkManager,
) : ViewModel() {

    private val _dialog = MutableStateFlow<DashboardDialog>(DashboardDialog.None)
    val dialog = _dialog

    val uiState = combine(
        budgetRepository.observeBudgetConfig(),
        syncManager.syncState,
        syncManager.connectionState,
    ) { budget, syncState, connectionState ->
        DashboardUiState(
            budget = budget,
            syncState = syncState,
            connectionState = connectionState,
            isLoading = false,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), DashboardUiState())

    init {
        triggerSync()
    }

    fun triggerSync() {
        val request = OneTimeWorkRequestBuilder<SyncWorker>()
            .setConstraints(Constraints(requiredNetworkType = NetworkType.CONNECTED))
            .build()
        workManager.enqueue(request)
    }

    fun showAccountTransfer(accountName: String) {
        _dialog.value = DashboardDialog.AccountTransfer(accountName)
    }

    fun showSpend(envelopeName: String) {
        _dialog.value = DashboardDialog.Spend(envelopeName)
    }

    fun showDeposit() {
        _dialog.value = DashboardDialog.Deposit
    }

    fun showEnvelopeTransfer() {
        _dialog.value = DashboardDialog.EnvelopeTransfer
    }

    fun showPaydayConfirm(name: String) {
        _dialog.value = DashboardDialog.PaydayConfirm(name)
    }

    fun onPaydayClick(payday: Payday) {
        _dialog.value = when (payday.type) {
            PaydayType.FIXED -> DashboardDialog.PaydayConfirm(payday.name)
            PaydayType.PERCENTAGE -> DashboardDialog.PaydayAmount(payday.name)
        }
    }

    fun dismissDialog() {
        _dialog.value = DashboardDialog.None
    }

    fun confirmPayday(name: String) {
        viewModelScope.launch {
            budgetRepository.recordPayday(name)
            dismissDialog()
            triggerSync()
        }
    }

    fun confirmPaydayAmount(name: String, amount: Double) {
        viewModelScope.launch {
            budgetRepository.recordPayday(name, amount)
            dismissDialog()
            triggerSync()
        }
    }

    fun confirmTransfer(source: String, destination: String, amount: Double, notes: String) {
        viewModelScope.launch {
            budgetRepository.recordTransfer(source, destination, amount, notes)
            dismissDialog()
            triggerSync()
        }
    }

    fun confirmSpend(envelope: String, amount: Double, notes: String) {
        viewModelScope.launch {
            budgetRepository.recordSpend(envelope, amount, notes)
            dismissDialog()
            triggerSync()
        }
    }

    fun confirmDeposit(toAccount: String, toEnvelope: String, amount: Double, notes: String) {
        viewModelScope.launch {
            budgetRepository.recordDeposit(toAccount, toEnvelope, amount, notes)
            dismissDialog()
            triggerSync()
        }
    }

    fun confirmEnvelopeTransfer(source: String, destination: String, amount: Double, notes: String) {
        viewModelScope.launch {
            budgetRepository.recordEnvelopeTransfer(source, destination, amount, notes)
            dismissDialog()
            triggerSync()
        }
    }
}
