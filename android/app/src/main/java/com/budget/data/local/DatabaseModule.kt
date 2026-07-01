package com.budget.data.local

import android.content.Context
import androidx.room.Room
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
object DatabaseModule {

    @Provides
    @Singleton
    fun provideDatabase(@ApplicationContext context: Context): BudgetDatabase =
        Room.databaseBuilder(context, BudgetDatabase::class.java, "budget.db")
            .fallbackToDestructiveMigration()
            .build()

    @Provides fun provideBudgetConfigDao(db: BudgetDatabase) = db.budgetConfigDao()
    @Provides fun provideTransactionDao(db: BudgetDatabase) = db.transactionDao()
    @Provides fun providePendingOpDao(db: BudgetDatabase) = db.pendingOpDao()
}
