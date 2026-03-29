import { fetchData } from './api.js';
import { API_ENDPOINTS } from './constants.js';

let spendingChart = null;
let incomeChart = null;
let netCashFlowChart = null;
let currentAggregation = 'monthly'; // 'daily', 'weekly', 'monthly', 'quarterly'
let currentTransactionsData = {}; // Store transactions per period key

export async function initStats() {
    const transactions = await fetchData(API_ENDPOINTS.TRANSACTIONS);
    if (!transactions) return;

    setupAggregationButtons(transactions);
    renderCharts(transactions);
}

function setupAggregationButtons(transactions) {
    const dailyBtn = document.getElementById('stats-daily');
    const weeklyBtn = document.getElementById('stats-weekly');
    const monthlyBtn = document.getElementById('stats-monthly');
    const quarterlyBtn = document.getElementById('stats-quarterly');

    const updateButtons = (active) => {
        [dailyBtn, weeklyBtn, monthlyBtn, quarterlyBtn].forEach(btn => {
            btn.classList.remove('bg-white', 'shadow-sm');
        });
        active.classList.add('bg-white', 'shadow-sm');
    };

    dailyBtn.onclick = () => {
        currentAggregation = 'daily';
        updateButtons(dailyBtn);
        renderCharts(transactions);
    };
    weeklyBtn.onclick = () => {
        currentAggregation = 'weekly';
        updateButtons(weeklyBtn);
        renderCharts(transactions);
    };
    monthlyBtn.onclick = () => {
        currentAggregation = 'monthly';
        updateButtons(monthlyBtn);
        renderCharts(transactions);
    };
    quarterlyBtn.onclick = () => {
        currentAggregation = 'quarterly';
        updateButtons(quarterlyBtn);
        renderCharts(transactions);
    };
}

function getPeriodKey(date, aggregation) {
    const d = new Date(date);
    if (aggregation === 'daily') {
        return d.toISOString().split('T')[0];
    } else if (aggregation === 'weekly') {
        const day = d.getUTCDay();
        const diff = d.getUTCDate() - day;
        d.setUTCDate(diff);
        return d.toISOString().split('T')[0];
    } else if (aggregation === 'monthly') {
        return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}-01`;
    } else if (aggregation === 'quarterly') {
        const quarter = Math.floor(d.getUTCMonth() / 3);
        const startMonth = quarter * 3 + 1;
        return `${d.getUTCFullYear()}-${String(startMonth).padStart(2, '0')}-01`;
    }
}

function formatLabel(key, aggregation) {
    const d = new Date(key + 'T00:00:00Z');
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    if (aggregation === 'daily' || aggregation === 'weekly') {
        return `${months[d.getUTCMonth()]} ${d.getUTCDate()}, ${d.getUTCFullYear()}`;
    } else if (aggregation === 'monthly') {
        return `${months[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
    } else if (aggregation === 'quarterly') {
        const quarter = Math.floor(d.getUTCMonth() / 3) + 1;
        return `Q${quarter} ${d.getUTCFullYear()}`;
    }
    return key;
}

function getPeriodSpan(key, aggregation) {
    const start = new Date(key + 'T00:00:00Z');
    const end = new Date(key + 'T00:00:00Z');
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    
    if (aggregation === 'daily') {
        return `${months[start.getUTCMonth()]} ${start.getUTCDate()}, ${start.getUTCFullYear()}`;
    } else if (aggregation === 'weekly') {
        end.setUTCDate(start.getUTCDate() + 6);
    } else if (aggregation === 'monthly') {
        end.setUTCMonth(start.getUTCMonth() + 1);
        end.setUTCDate(0);
    } else if (aggregation === 'quarterly') {
        end.setUTCMonth(start.getUTCMonth() + 3);
        end.setUTCDate(0);
    }
    
    return `${months[start.getUTCMonth()]} ${start.getUTCDate()} - ${months[end.getUTCMonth()]} ${end.getUTCDate()}, ${end.getUTCFullYear()}`;
}

function getDaysInPeriod(key, aggregation) {
    const start = new Date(key + 'T00:00:00Z');
    const end = new Date(key + 'T00:00:00Z');
    if (aggregation === 'daily') return 1;
    if (aggregation === 'weekly') return 7;
    if (aggregation === 'monthly') {
        end.setUTCMonth(start.getUTCMonth() + 1);
        end.setUTCDate(0);
        return end.getUTCDate();
    }
    if (aggregation === 'quarterly') {
        const next = new Date(key + 'T00:00:00Z');
        next.setUTCMonth(start.getUTCMonth() + 3);
        return Math.round((next - start) / (1000 * 60 * 60 * 24));
    }
    return 1;
}

function renderCharts(transactions) {
    if (!transactions || transactions.length === 0) return;

    const sortedTx = [...transactions].sort((a, b) => new Date(a.date) - new Date(b.date));
    const aggregated = {};
    const startDate = new Date(sortedTx[0].date);
    const endDate = new Date();

    let currentKey = getPeriodKey(startDate, currentAggregation);
    let current = new Date(currentKey + 'T00:00:00Z');
    
    const endKey = getPeriodKey(endDate, currentAggregation);
    const endLimit = new Date(endKey + 'T00:00:00Z');

    while (current <= endLimit) {
        const key = getPeriodKey(current, currentAggregation);
        aggregated[key] = { spending: 0, income: 0, transactions: [] };
        
        if (currentAggregation === 'daily') {
            current.setUTCDate(current.getUTCDate() + 1);
        } else if (currentAggregation === 'weekly') {
            current.setUTCDate(current.getUTCDate() + 7);
        } else if (currentAggregation === 'monthly') {
            current.setUTCMonth(current.getUTCMonth() + 1);
        } else if (currentAggregation === 'quarterly') {
            current.setUTCMonth(current.getUTCMonth() + 3);
        }
    }

    sortedTx.forEach(tx => {
        const key = getPeriodKey(tx.date, currentAggregation);
        if (aggregated[key]) {
            if (tx.type === 'Spending') {
                aggregated[key].spending += tx.amount;
                aggregated[key].transactions.push(tx);
            } else if (tx.type === 'Payday' || tx.type === 'Deposit') {
                aggregated[key].income += tx.amount;
                aggregated[key].transactions.push(tx);
            }
        }
    });

    const sortedKeys = Object.keys(aggregated).sort();
    currentTransactionsData = aggregated;

    const labels = sortedKeys.map(k => formatLabel(k, currentAggregation));
    const spendingData = sortedKeys.map(k => aggregated[k].spending);
    const incomeData = sortedKeys.map(k => aggregated[k].income);
    const netCashFlowData = sortedKeys.map(k => aggregated[k].income - aggregated[k].spending);

    spendingChart = updateChart('spendingChart', spendingChart, 'Spending', labels, spendingData, 'rgba(239, 68, 68, 0.5)', 'rgb(239, 68, 68)', sortedKeys, 'spending');
    incomeChart = updateChart('incomeChart', incomeChart, 'Income', labels, incomeData, 'rgba(34, 197, 94, 0.5)', 'rgb(34, 197, 94)', sortedKeys, 'income');
    netCashFlowChart = updateChart('netCashFlowChart', netCashFlowChart, 'Net Cash Flow', labels, netCashFlowData, 'rgba(59, 130, 246, 0.5)', 'rgb(59, 130, 246)', sortedKeys, 'net');
}

function updateChart(canvasId, chartInstance, label, labels, data, bgColor, borderColor, sortedKeys, type) {
    if (chartInstance) {
        chartInstance.destroy();
    }

    const ctx = document.getElementById(canvasId).getContext('2d');
    const hoverPopup = document.getElementById('hover-log-popup');
    const hoverContent = document.getElementById('hover-log-content');
    const hoverHeader = document.getElementById('hover-log-header');

    return new Chart(ctx, {
        type: 'line',
        data: {
            labels: labels,
            datasets: [{
                label: label,
                data: data,
                backgroundColor: bgColor,
                borderColor: borderColor,
                borderWidth: 2,
                tension: 0.1,
                fill: true,
                pointRadius: (context) => {
                    const val = context.dataset.data[context.dataIndex];
                    return val === 0 ? 0 : 4;
                },
                pointHoverRadius: (context) => {
                    const val = context.dataset.data[context.dataIndex];
                    return val === 0 ? 0 : 6;
                }
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            onHover: (event, elements) => {
                const nativeEvent = event.native;
                if (elements && elements.length > 0) {
                    const index = elements[0].index;
                    const key = sortedKeys[index];
                    const periodData = currentTransactionsData[key];
                    const val = data[index];
                    
                    let filteredTxs = periodData.transactions;
                    if (type === 'spending') {
                        filteredTxs = filteredTxs.filter(tx => tx.type === 'Spending');
                    } else if (type === 'income') {
                        filteredTxs = filteredTxs.filter(tx => tx.type === 'Payday' || tx.type === 'Deposit');
                    }

                    if (filteredTxs.length > 0) {
                        const spanStr = getPeriodSpan(key, currentAggregation);
                        const days = getDaysInPeriod(key, currentAggregation);
                        const avg = val / days;
                        
                        let valueColor = val < 0 ? 'text-red-600' : 'text-green-600';
                        if (type === 'spending') {
                            valueColor = val > 0 ? 'text-red-600' : 'text-green-600';
                        }

                        hoverHeader.innerHTML = `
                            <div class="flex justify-between items-center">
                                <span class="text-sm font-semibold text-gray-800">${spanStr}</span>
                                <div class="text-right">
                                    <span class="block text-lg font-bold ${valueColor}">${val.toFixed(2)}</span>
                                    ${days > 1 ? `<span class="text-xs text-gray-500">Avg: ${avg.toFixed(2)} / day</span>` : ''}
                                </div>
                            </div>
                        `;

                        renderHoverTransactions(filteredTxs, hoverContent);
                        hoverPopup.classList.remove('hidden');
                        
                        let x = nativeEvent.clientX + 20;
                        let y = nativeEvent.clientY + 20;
                        
                        setTimeout(() => {
                            if (x + hoverPopup.offsetWidth > window.innerWidth) {
                                x = nativeEvent.clientX - hoverPopup.offsetWidth - 20;
                            }
                            if (y + hoverPopup.offsetHeight > window.innerHeight) {
                                y = nativeEvent.clientY - hoverPopup.offsetHeight - 20;
                            }
                            hoverPopup.style.left = `${x}px`;
                            hoverPopup.style.top = `${y}px`;
                        }, 0);
                        
                    } else {
                        hoverPopup.classList.add('hidden');
                    }
                } else {
                    hoverPopup.classList.add('hidden');
                }
            },
            scales: {
                y: {
                    beginAtZero: true
                }
            },
            plugins: {
                legend: {
                    display: false
                },
                tooltip: {
                    enabled: false
                }
            }
        }
    });
}

function renderHoverTransactions(transactions, container) {
    container.innerHTML = '';
    transactions.forEach(tx => {
        const date = new Date(tx.date).toLocaleString([], { dateStyle: 'short', timeStyle: 'short' });
        const amount = tx.amount.toFixed(2);
        const amountColor = tx.type === 'Spending' ? 'text-red-600' : 'text-green-600';
        const description = tx.description || `${tx.type}`;
        const notes = tx.notes || '';

        const row = `
            <tr class="border-b last:border-0 text-xs">
                <td class="py-1 px-2 text-gray-600 whitespace-nowrap">${date}</td>
                <td class="py-1 px-2 text-gray-600">${tx.type}</td>
                <td class="py-1 px-2 text-gray-600">${description}</td>
                <td class="py-1 px-2 font-semibold ${amountColor}">${amount}</td>
                <td class="py-1 px-2 text-gray-600">${notes}</td>
            </tr>
        `;
        container.innerHTML += row;
    });
}
