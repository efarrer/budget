package com.budget.data.remote

import com.budget.data.settings.UserPreferences
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.logging.HttpLoggingInterceptor
import retrofit2.Retrofit
import java.util.concurrent.TimeUnit
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
object NetworkModule {

    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        encodeDefaults = false
    }

    @Provides
    @Singleton
    fun provideJson(): Json = json

    @Provides
    @Singleton
    fun provideOkHttpClient(prefs: UserPreferences): OkHttpClient {
        val dynamicUrlInterceptor = Interceptor { chain ->
            val activeUrl = prefs.activeUrl.value
            val original = chain.request()
            if (activeUrl.isBlank()) {
                chain.proceed(original)
            } else {
                val newBase = activeUrl.toHttpUrlOrNull()
                if (newBase == null) chain.proceed(original)
                else chain.proceed(rewriteUrl(original, newBase))
            }
        }

        return OkHttpClient.Builder()
            .addInterceptor(dynamicUrlInterceptor)
            .addInterceptor(HttpLoggingInterceptor().apply {
                level = HttpLoggingInterceptor.Level.BASIC
            })
            .connectTimeout(5, TimeUnit.SECONDS)
            .readTimeout(15, TimeUnit.SECONDS)
            .writeTimeout(15, TimeUnit.SECONDS)
            .build()
    }

    private fun rewriteUrl(request: Request, newBase: HttpUrl): Request {
        val originalUrl = request.url
        val newUrl = newBase.newBuilder()
            .encodedPath(originalUrl.encodedPath)
            .encodedQuery(originalUrl.encodedQuery)
            .build()
        return request.newBuilder().url(newUrl).build()
    }

    @Provides
    @Singleton
    fun provideRetrofit(client: OkHttpClient): Retrofit =
        Retrofit.Builder()
            .baseUrl("http://localhost/")
            .client(client)
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()

    @Provides
    @Singleton
    fun provideApi(retrofit: Retrofit): BudgetApi = retrofit.create(BudgetApi::class.java)
}
