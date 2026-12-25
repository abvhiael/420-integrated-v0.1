plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
fun configured(name:String):String {
 val value=providers.gradleProperty(name).orElse("").get()
 require(value.matches(Regex("[A-Za-z0-9._:/-]{0,512}"))) { "Invalid native configuration" }
 return "\"$value\""
}
android {
 namespace="org.integrated420.shutterbud"; compileSdk=35
 defaultConfig {
  applicationId="org.integrated420.shutterbud"; minSdk=28; targetSdk=35; versionCode=1; versionName="0.1.0"
  testInstrumentationRunner="androidx.test.runner.AndroidJUnitRunner"
  for(key in listOf("SB_FCM_PROJECT","SB_FCM_APP","SB_FCM_SENDER","SB_FCM_API_KEY")) buildConfigField("String",key,configured(key))
 }
 buildFeatures { buildConfig=true }
 buildTypes { release { isMinifyEnabled=false; signingConfig=null } }
 compileOptions { sourceCompatibility=JavaVersion.VERSION_17; targetCompatibility=JavaVersion.VERSION_17 }
 packaging { resources.excludes += setOf("META-INF/DEPENDENCIES","META-INF/LICENSE*","META-INF/NOTICE*") }
}
dependencies {
 implementation("androidx.webkit:webkit:1.12.1")
 implementation("androidx.work:work-runtime-ktx:2.10.0")
 implementation("androidx.core:core:1.15.0")
 implementation("com.google.firebase:firebase-messaging:24.1.2")
 androidTestImplementation("androidx.test:runner:1.6.2")
 androidTestImplementation("androidx.test.ext:junit:1.2.1")
 androidTestImplementation("androidx.test:core:1.6.1")
}

// Preserve the qualified JVM target and Kotlin 2.0 source/metadata contract.
kotlin { compilerOptions {
 jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
 languageVersion.set(org.jetbrains.kotlin.gradle.dsl.KotlinVersion.KOTLIN_2_0)
 apiVersion.set(org.jetbrains.kotlin.gradle.dsl.KotlinVersion.KOTLIN_2_0)
} }
