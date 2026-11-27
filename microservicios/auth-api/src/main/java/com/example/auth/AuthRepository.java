package com.example.auth;

import java.util.List;
import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

/** Acceso a auth.db: credenciales, intentos de login y sesiones. */
@Repository
public class AuthRepository {

    private final JdbcTemplate jdbc;

    public AuthRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    public Optional<String> findPasswordHash(String email) {
        List<String> result = jdbc.queryForList(
                "SELECT password_hash FROM credentials WHERE email = ?", String.class, email);
        return result.stream().findFirst();
    }

    public boolean existsByEmail(String email) {
        Integer count = jdbc.queryForObject(
                "SELECT COUNT(*) FROM credentials WHERE email = ?", Integer.class, email);
        return count != null && count > 0;
    }

    public void createCredential(String email, String passwordHash) {
        jdbc.update("INSERT INTO credentials (email, password_hash) VALUES (?, ?)", email, passwordHash);
    }

    public void logAttempt(String email, boolean success) {
        jdbc.update("INSERT INTO login_attempts (email, success) VALUES (?, ?)", email, success ? 1 : 0);
    }

    /** Crea una sesión y devuelve su token. */
    public String createSession(String email) {
        String token = UUID.randomUUID().toString();
        jdbc.update("INSERT INTO sessions (token, email) VALUES (?, ?)", token, email);
        return token;
    }
}
