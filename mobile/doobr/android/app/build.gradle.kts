plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
fun configured(name:String):String {
 val value=providers.gradleProperty(name).orElse("").get()
 require(value.matches(Regex("[A-Za-z0-9._:/-]{0,512}"))) { "Invalid native configuration" }
 return "\"$value\""
}
android {
 namespace = "org.integrated420.doobr"; compileSdk = 35
 defaultConfig {
  applicationId = "org.integrated420.doobr"; minSdk = 28; targetSdk = 35; versionCode = 1; versionName = "0.1.0"
  testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
  for (key in listOf("DOOBR_ORIGIN","DOOBR_FCM_PROJECT","DOOBR_FCM_APP","DOOBR_FCM_SENDER","DOOBR_FCM_API_KEY"))
   buildConfigField("String",key,configured(key))
 }
 buildFeatures { buildConfig = true }
 buildTypes { release { isMinifyEnabled = true; isShrinkResources = true; signingConfig = null; proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro") } }
 compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
 kotlinOptions { jvmTarget = "17" }
 packaging { resources.excludes += setOf("META-INF/DEPENDENCIES","META-INF/LICENSE*","META-INF/NOTICE*") }
}
dependencies {
 implementation("com.google.firebase:firebase-messaging:24.1.2")
 androidTestImplementation("androidx.test:runner:1.6.2")
 androidTestImplementation("androidx.test.ext:junit:1.2.1")
 androidTestImplementation("androidx.test:core:1.6.1")
}
