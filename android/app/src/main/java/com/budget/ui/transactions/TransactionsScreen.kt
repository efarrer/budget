package com.budget.ui.transactions

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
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
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.budget.domain.model.Transaction
import java.text.NumberFormat
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

@Composable
fun TransactionsScreen(viewModel: TransactionsViewModel = hiltViewModel()) {
    val transactions by viewModel.uiState.collectAsStateWithLifecycle()
    var rollbackTarget by remember { mutableStateOf<Transaction?>(null) }

    if (transactions.isEmpty()) {
        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            Text("No transactions yet.", color = Color.Gray)
        }
        return
    }

    Column(Modifier.fillMaxSize()) {
        Text(
            "Transaction Log",
            style = MaterialTheme.typography.titleLarge,
            fontWeight = FontWeight.Bold,
            modifier = Modifier.padding(16.dp),
        )

        LazyColumn(Modifier.fillMaxSize()) {
            items(transactions, key = { it.id }) { tx ->
                TransactionItem(
                    transaction = tx,
                    onRollbackClick = { rollbackTarget = tx },
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 16.dp))
            }
        }
    }

    rollbackTarget?.let { tx ->
        AlertDialog(
            onDismissRequest = { rollbackTarget = null },
            title = { Text("Rollback Transaction?") },
            text = {
                Text(
                    "This will undo \"${tx.description ?: tx.type}\" and all transactions after it. " +
                        "The rollback will be sent to the server on next sync."
                )
            },
            confirmButton = {
                Button(onClick = {
                    viewModel.rollback(tx.id)
                    rollbackTarget = null
                }) { Text("Rollback") }
            },
            dismissButton = {
                TextButton(onClick = { rollbackTarget = null }) { Text("Cancel") }
            },
        )
    }
}

@Composable
private fun TransactionItem(
    transaction: Transaction,
    onRollbackClick: () -> Unit,
) {
    var expanded by remember { mutableStateOf(false) }

    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        onClick = { expanded = !expanded },
    ) {
        Column(Modifier.padding(12.dp)) {
            Row(
                Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        transaction.description ?: transaction.type,
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.Medium,
                    )
                    Text(
                        transaction.type,
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(
                        formatDate(transaction.date),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                val amountColor = when (transaction.type) {
                    "Spending" -> MaterialTheme.colorScheme.error
                    "Payday", "Deposit" -> Color(0xFF2E7D32)
                    else -> Color.Unspecified
                }
                Text(
                    formatCurrency(transaction.amount),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.Bold,
                    color = amountColor,
                )
            }

            if (transaction.isPending) {
                Text(
                    "Pending sync",
                    style = MaterialTheme.typography.labelSmall,
                    color = Color(0xFFF57C00),
                )
            }

            if (expanded) {
                Spacer(Modifier.height(8.dp))
                if (!transaction.notes.isNullOrBlank()) {
                    Text(transaction.notes, style = MaterialTheme.typography.bodySmall)
                    Spacer(Modifier.height(4.dp))
                }
                if (!transaction.isPending) {
                    TextButton(
                        onClick = onRollbackClick,
                        modifier = Modifier.align(Alignment.End),
                    ) {
                        Text("Rollback to here", color = MaterialTheme.colorScheme.error)
                    }
                }
            }
        }
    }
}

private fun formatDate(isoDate: String): String = try {
    val inputFmt = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.getDefault())
    val outputFmt = SimpleDateFormat("MMM d, yyyy h:mm a", Locale.getDefault())
    outputFmt.format(inputFmt.parse(isoDate) ?: Date())
} catch (_: Exception) {
    isoDate
}

private fun formatCurrency(amount: Double): String =
    NumberFormat.getCurrencyInstance(Locale.US).format(amount)
