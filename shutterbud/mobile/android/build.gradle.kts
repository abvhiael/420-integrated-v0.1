// SB-19: advisory-backed build-tool versions; do not force application dependencies.
buildscript {
 configurations.classpath {
  resolutionStrategy.force(
   "com.google.guava:guava:33.7.2-jre",
   "com.google.protobuf:protobuf-java:3.25.5",
   "com.google.protobuf:protobuf-java-util:3.25.5",
   "commons-io:commons-io:2.14.0",
   "org.apache.commons:commons-compress:1.26.0",
   "org.apache.commons:commons-lang3:3.18.0", // GHSA-j288-q9x7-2f5v
   "org.bitbucket.b_c:jose4j:0.9.6",
   "org.jdom:jdom2:2.0.6.1",
   "io.netty:netty-buffer:4.1.137.Final",
   "io.netty:netty-codec-http2:4.1.137.Final",
   "io.netty:netty-codec-http:4.1.137.Final",
   "io.netty:netty-codec-socks:4.1.137.Final",
   "io.netty:netty-codec:4.1.137.Final",
   "io.netty:netty-common:4.1.137.Final",
   "io.netty:netty-handler-proxy:4.1.137.Final",
   "io.netty:netty-handler:4.1.137.Final",
   "io.netty:netty-resolver:4.1.137.Final",
   "io.netty:netty-transport-native-unix-common:4.1.137.Final",
   "io.netty:netty-transport:4.1.137.Final",
   "org.bouncycastle:bcpkix-jdk18on:1.85",
   "org.bouncycastle:bcprov-jdk18on:1.85",
   "org.bouncycastle:bcutil-jdk18on:1.85"
  )
 }
}
plugins {
 id("com.android.application") version "8.7.3" apply false
 id("org.jetbrains.kotlin.android") version "2.4.20" apply false
}
