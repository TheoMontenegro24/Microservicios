package com.example.auth;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import org.springframework.security.crypto.password.PasswordEncoder;

@SpringBootApplication
public class AuthApplication {

    public static void main(String[] args) throws IOException {
        // Asegura que exista la carpeta de la base de datos antes de conectar
        String dbPath = System.getenv().getOrDefault("DB_PATH", "./data/auth.db");
        Files.createDirectories(Path.of(dbPath).toAbsolutePath().getParent());

        SpringApplication.run(AuthApplication.class, args);
    }

    @Bean
    public PasswordEncoder passwordEncoder() {
        return new BCryptPasswordEncoder();
    }
}
