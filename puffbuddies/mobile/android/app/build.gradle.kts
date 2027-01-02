plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
android {
    namespace = "org.fourtwenty.puffbuddies"
    compileSdk = 35
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
    defaultConfig {
        applicationId = "org.fourtwenty.puffbuddies"
        minSdk = 34
        targetSdk = 35
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        versionCode = 1
        versionName = "0.1.0"
        manifestPlaceholders["puffBuddiesLinkHost"] = providers.gradleProperty("PUFFBUDDIES_LINK_HOST").orNull ?: "invalid.example"
        manifestPlaceholders["puffBuddiesAPIBase"] = providers.gradleProperty("PUFFBUDDIES_API_BASE").orNull ?: ""
    }
}

dependencies {
    androidTestImplementation("androidx.test:core:1.6.1")
    androidTestImplementation("androidx.test:runner:1.6.2")
    androidTestImplementation("androidx.test:rules:1.6.1")
    androidTestImplementation("androidx.test.ext:junit:1.2.1")
    androidTestImplementation("androidx.test.uiautomator:uiautomator:2.3.0")
}
