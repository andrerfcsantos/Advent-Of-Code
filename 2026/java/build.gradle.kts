plugins {
    id("java")
    id("application")
    id("com.diffplug.spotless") version "7.0.3"
}

group = "com.asantosdev"
version = "1.0-SNAPSHOT"

java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(24)
    }
}

repositories {
    mavenCentral()
}

dependencies {
    implementation("com.google.guava:guava:33.4.8-jre")
    implementation("info.picocli:picocli:4.7.7")

    testImplementation(platform("org.junit:junit-bom:5.10.0"))
    testImplementation("org.junit.jupiter:junit-jupiter")
    testRuntimeOnly("org.junit.platform:junit-platform-launcher")
}

application {
    mainClass.set("com.asantosdev.AdventOfCode")
}

tasks.named<JavaExec>("run") {
    // Run from the project folder so the default input dir (../inputs) resolves correctly.
    workingDir = projectDir
    standardInput = System.`in`
    // Print emojis correctly on Windows consoles.
    jvmArgs("-Dstdout.encoding=UTF-8", "-Dstderr.encoding=UTF-8")
}

tasks.test {
    useJUnitPlatform()
}

spotless {
    java {
        target("src/**/*.java")
        googleJavaFormat("1.28.0")
    }
}
