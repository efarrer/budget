package com.budget.ui.dashboard

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.SwapHoriz
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.budget.domain.model.BudgetConfig
import com.budget.domain.model.Payday
import com.budget.ui.components.SyncStatusChip
import java.text.NumberFormat
import java.util.Locale

@Composable
fun DashboardScreen(viewModel: DashboardViewModel = hiltViewModel()) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val dialog by viewModel.dialog.collectAsStateWithLifecycle()

    if (uiState.isLoading && uiState.budget == null) {
        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            CircularProgressIndicator()
        }
        return
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Row(
            Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                uiState.budget?.name ?: "Budget",
                style = MaterialTheme.typography.headlineSmall,
                fontWeight = FontWeight.Bold,
            )
            SyncStatusChip(
                syncState = uiState.syncState,
                connectionState = uiState.connectionState,
                onSyncClick = viewModel::triggerSync,
            )
        }

        uiState.budget?.let { budget ->
            AccountsSection(budget, onAccountClick = viewModel::showAccountTransfer)
            EnvelopesSection(budget, onEnvelopeClick = viewModel::showSpend)
            ActionsSection(
                budget = budget,
                onPayday = viewModel::onPaydayClick,
                onDeposit = viewModel::showDeposit,
                onEnvelopeTransfer = viewModel::showEnvelopeTransfer,
            )
        } ?: Text("No data. Connect to your server to sync.", color = Color.Gray)
    }

    // Dialogs
    when (val d = dialog) {
        is DashboardDialog.PaydayConfirm -> AlertDialog(
            onDismissRequest = viewModel::dismissDialog,
            title = { Text("Record Payday") },
            text = { Text("Record \"${d.name}\" payday deposit?") },
            confirmButton = {
                Button(onClick = { viewModel.confirmPayday(d.name) }) { Text("Confirm") }
            },
            dismissButton = {
                TextButton(onClick = viewModel::dismissDialog) { Text("Cancel") }
            },
        )
        is DashboardDialog.PaydayAmount -> PaydayAmountDialog(
            name = d.name,
            onConfirm = { amount -> viewModel.confirmPaydayAmount(d.name, amount) },
            onDismiss = viewModel::dismissDialog,
        )
        is DashboardDialog.AccountTransfer -> {
            uiState.budget?.let { budget ->
                AccountTransferDialog(
                    fromAccount = d.fromAccount,
                    accounts = budget.accounts.map { it.name },
                    onConfirm = { dest, amount, notes ->
                        viewModel.confirmTransfer(d.fromAccount, dest, amount, notes)
                    },
                    onDismiss = viewModel::dismissDialog,
                )
            }
        }
        is DashboardDialog.Spend -> {
            SpendDialog(
                envelope = d.envelope,
                onConfirm = { amount, notes -> viewModel.confirmSpend(d.envelope, amount, notes) },
                onDismiss = viewModel::dismissDialog,
            )
        }
        is DashboardDialog.Deposit -> {
            uiState.budget?.let { budget ->
                DepositDialog(
                    accounts = budget.accounts.map { it.name },
                    envelopes = budget.envelopes.map { it.name },
                    onConfirm = viewModel::confirmDeposit,
                    onDismiss = viewModel::dismissDialog,
                )
            }
        }
        is DashboardDialog.EnvelopeTransfer -> {
            uiState.budget?.let { budget ->
                EnvelopeTransferDialog(
                    envelopes = budget.envelopes.map { it.name },
                    onConfirm = viewModel::confirmEnvelopeTransfer,
                    onDismiss = viewModel::dismissDialog,
                )
            }
        }
        DashboardDialog.None -> {}
    }
}

@Composable
private fun AccountsSection(budget: BudgetConfig, onAccountClick: (String) -> Unit) {
    Text("Accounts", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
    budget.accounts.forEach { account ->
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .clickable { onAccountClick(account.name) },
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer),
        ) {
            Row(
                Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(account.name, style = MaterialTheme.typography.bodyLarge)
                Text(
                    formatCurrency(account.balance),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                )
            }
        }
    }
}

@Composable
private fun EnvelopesSection(budget: BudgetConfig, onEnvelopeClick: (String) -> Unit) {
    Text("Envelopes", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
    budget.envelopes.forEach { envelope ->
        val overBudget = envelope.recommendedMaximum > 0 && envelope.balance > envelope.recommendedMaximum
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .clickable { onEnvelopeClick(envelope.name) },
            colors = CardDefaults.cardColors(
                containerColor = if (overBudget)
                    MaterialTheme.colorScheme.errorContainer
                else
                    MaterialTheme.colorScheme.surfaceVariant,
            ),
        ) {
            Column(Modifier.padding(16.dp)) {
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                ) {
                    Text(envelope.name, style = MaterialTheme.typography.bodyLarge)
                    Text(
                        formatCurrency(envelope.balance),
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                        color = if (overBudget) MaterialTheme.colorScheme.error else Color.Unspecified,
                    )
                }
                if (envelope.recommendedMaximum > 0) {
                    Spacer(Modifier.height(8.dp))
                    LinearProgressIndicator(
                        progress = { (envelope.balance / envelope.recommendedMaximum).toFloat().coerceIn(0f, 1f) },
                        modifier = Modifier.fillMaxWidth(),
                        color = if (overBudget) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary,
                    )
                    Text(
                        "Max: ${formatCurrency(envelope.recommendedMaximum)}",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ActionsSection(
    budget: BudgetConfig,
    onPayday: (Payday) -> Unit,
    onDeposit: () -> Unit,
    onEnvelopeTransfer: () -> Unit,
) {
    Text("Actions", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)

    if (budget.paydays.isNotEmpty()) {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            budget.paydays.forEach { payday ->
                FilledTonalButton(onClick = { onPayday(payday) }) {
                    Text(payday.name)
                }
            }
        }
    }

    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        FilledTonalButton(onClick = onDeposit, modifier = Modifier.weight(1f)) {
            Icon(Icons.Default.Add, contentDescription = null)
            Spacer(Modifier.width(4.dp))
            Text("Deposit")
        }
        FilledTonalButton(onClick = onEnvelopeTransfer, modifier = Modifier.weight(1f)) {
            Icon(Icons.Default.SwapHoriz, contentDescription = null)
            Spacer(Modifier.width(4.dp))
            Text("Transfer")
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun AccountTransferDialog(
    fromAccount: String,
    accounts: List<String>,
    onConfirm: (destination: String, amount: Double, notes: String) -> Unit,
    onDismiss: () -> Unit,
) {
    var destination by remember { mutableStateOf(accounts.firstOrNull { it != fromAccount } ?: "") }
    var amount by remember { mutableStateOf("") }
    var notes by remember { mutableStateOf("") }
    var expanded by remember { mutableStateOf(false) }
    val destinations = accounts.filter { it != fromAccount }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Transfer from $fromAccount") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                ExposedDropdownMenuBox(expanded = expanded, onExpandedChange = { expanded = it }) {
                    OutlinedTextField(
                        value = destination,
                        onValueChange = {},
                        readOnly = true,
                        label = { Text("To Account") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded) },
                        modifier = Modifier
                            .fillMaxWidth()
                            .menuAnchor(),
                    )
                    ExposedDropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
                        destinations.forEach { dest ->
                            DropdownMenuItem(
                                text = { Text(dest) },
                                onClick = { destination = dest; expanded = false },
                            )
                        }
                    }
                }
                OutlinedTextField(
                    value = amount, onValueChange = { amount = it },
                    label = { Text("Amount") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = notes, onValueChange = { notes = it },
                    label = { Text("Notes (optional)") },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val amt = amount.toDoubleOrNull() ?: return@Button
                    onConfirm(destination, amt, notes)
                },
                enabled = destination.isNotBlank() && amount.toDoubleOrNull() != null,
            ) { Text("Transfer") }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

@Composable
private fun SpendDialog(
    envelope: String,
    onConfirm: (amount: Double, notes: String) -> Unit,
    onDismiss: () -> Unit,
) {
    var amount by remember { mutableStateOf("") }
    var notes by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Spend from $envelope") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = amount, onValueChange = { amount = it },
                    label = { Text("Amount") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = notes, onValueChange = { notes = it },
                    label = { Text("Notes (optional)") },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val amt = amount.toDoubleOrNull() ?: return@Button
                    onConfirm(amt, notes)
                },
                enabled = amount.toDoubleOrNull() != null,
            ) { Text("Record Spend") }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

@Composable
private fun PaydayAmountDialog(
    name: String,
    onConfirm: (amount: Double) -> Unit,
    onDismiss: () -> Unit,
) {
    var amount by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Record \"$name\" Payday") },
        text = {
            OutlinedTextField(
                value = amount, onValueChange = { amount = it },
                label = { Text("Amount") },
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                modifier = Modifier.fillMaxWidth(),
            )
        },
        confirmButton = {
            Button(
                onClick = {
                    val amt = amount.toDoubleOrNull() ?: return@Button
                    onConfirm(amt)
                },
                enabled = (amount.toDoubleOrNull() ?: 0.0) > 0.0,
            ) { Text("Confirm") }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DepositDialog(
    accounts: List<String>,
    envelopes: List<String>,
    onConfirm: (toAccount: String, toEnvelope: String, amount: Double, notes: String) -> Unit,
    onDismiss: () -> Unit,
) {
    var toAccount by remember { mutableStateOf(accounts.firstOrNull() ?: "") }
    var toEnvelope by remember { mutableStateOf(envelopes.firstOrNull() ?: "") }
    var amount by remember { mutableStateOf("") }
    var notes by remember { mutableStateOf("") }
    var accountExpanded by remember { mutableStateOf(false) }
    var envelopeExpanded by remember { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Record Deposit") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                ExposedDropdownMenuBox(expanded = accountExpanded, onExpandedChange = { accountExpanded = it }) {
                    OutlinedTextField(
                        value = toAccount, onValueChange = {}, readOnly = true,
                        label = { Text("To Account") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(accountExpanded) },
                        modifier = Modifier.fillMaxWidth().menuAnchor(),
                    )
                    ExposedDropdownMenu(expanded = accountExpanded, onDismissRequest = { accountExpanded = false }) {
                        accounts.forEach { acc ->
                            DropdownMenuItem(text = { Text(acc) }, onClick = { toAccount = acc; accountExpanded = false })
                        }
                    }
                }
                ExposedDropdownMenuBox(expanded = envelopeExpanded, onExpandedChange = { envelopeExpanded = it }) {
                    OutlinedTextField(
                        value = toEnvelope, onValueChange = {}, readOnly = true,
                        label = { Text("To Envelope") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(envelopeExpanded) },
                        modifier = Modifier.fillMaxWidth().menuAnchor(),
                    )
                    ExposedDropdownMenu(expanded = envelopeExpanded, onDismissRequest = { envelopeExpanded = false }) {
                        envelopes.forEach { env ->
                            DropdownMenuItem(text = { Text(env) }, onClick = { toEnvelope = env; envelopeExpanded = false })
                        }
                    }
                }
                OutlinedTextField(
                    value = amount, onValueChange = { amount = it },
                    label = { Text("Amount") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = notes, onValueChange = { notes = it },
                    label = { Text("Notes (optional)") },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val amt = amount.toDoubleOrNull() ?: return@Button
                    onConfirm(toAccount, toEnvelope, amt, notes)
                },
                enabled = toAccount.isNotBlank() && toEnvelope.isNotBlank() && amount.toDoubleOrNull() != null,
            ) { Text("Deposit") }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun EnvelopeTransferDialog(
    envelopes: List<String>,
    onConfirm: (source: String, destination: String, amount: Double, notes: String) -> Unit,
    onDismiss: () -> Unit,
) {
    var source by remember { mutableStateOf(envelopes.firstOrNull() ?: "") }
    var destination by remember { mutableStateOf(envelopes.getOrNull(1) ?: "") }
    var amount by remember { mutableStateOf("") }
    var notes by remember { mutableStateOf("") }
    var sourceExpanded by remember { mutableStateOf(false) }
    var destExpanded by remember { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Transfer Between Envelopes") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                ExposedDropdownMenuBox(expanded = sourceExpanded, onExpandedChange = { sourceExpanded = it }) {
                    OutlinedTextField(
                        value = source, onValueChange = {}, readOnly = true,
                        label = { Text("From Envelope") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(sourceExpanded) },
                        modifier = Modifier.fillMaxWidth().menuAnchor(),
                    )
                    ExposedDropdownMenu(expanded = sourceExpanded, onDismissRequest = { sourceExpanded = false }) {
                        envelopes.forEach { env ->
                            DropdownMenuItem(text = { Text(env) }, onClick = { source = env; sourceExpanded = false })
                        }
                    }
                }
                ExposedDropdownMenuBox(expanded = destExpanded, onExpandedChange = { destExpanded = it }) {
                    OutlinedTextField(
                        value = destination, onValueChange = {}, readOnly = true,
                        label = { Text("To Envelope") },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(destExpanded) },
                        modifier = Modifier.fillMaxWidth().menuAnchor(),
                    )
                    ExposedDropdownMenu(expanded = destExpanded, onDismissRequest = { destExpanded = false }) {
                        envelopes.filter { it != source }.forEach { env ->
                            DropdownMenuItem(text = { Text(env) }, onClick = { destination = env; destExpanded = false })
                        }
                    }
                }
                OutlinedTextField(
                    value = amount, onValueChange = { amount = it },
                    label = { Text("Amount") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = notes, onValueChange = { notes = it },
                    label = { Text("Notes (optional)") },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val amt = amount.toDoubleOrNull() ?: return@Button
                    onConfirm(source, destination, amt, notes)
                },
                enabled = source.isNotBlank() && destination.isNotBlank() && source != destination && amount.toDoubleOrNull() != null,
            ) { Text("Transfer") }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

private fun formatCurrency(amount: Double): String =
    NumberFormat.getCurrencyInstance(Locale.US).format(amount)
