package com.example.auth;

import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Optional;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class AuthController {

    // Cuerpos de las peticiones
    public record LoginRequest(String email, String password) {}
    public record RegisterRequest(String email, String password) {}

    private final AuthRepository repository;
    private final PasswordEncoder encoder;

    public AuthController(AuthRepository repository, PasswordEncoder encoder) {
        this.repository = repository;
        this.encoder = encoder;
    }

    @GetMapping("/health")
    public Map<String, String> health() {
        return Map.of("status", "ok", "service", "auth-api");
    }

    @PostMapping("/auth/login")
    public ResponseEntity<Map<String, Object>> login(@RequestBody LoginRequest request) {
        String email = normalize(request.email());
        String password = request.password();

        if (email.isEmpty() || password == null || password.isEmpty()) {
            return ResponseEntity.badRequest().body(Map.of("error", "email y password son obligatorios"));
        }

        Optional<String> hash = repository.findPasswordHash(email);
        boolean valid = hash.isPresent() && encoder.matches(password, hash.get());
        repository.logAttempt(email, valid);

        Map<String, Object> body = new LinkedHashMap<>();
        if (valid) {
            body.put("valid", true);
            body.put("message", "Credenciales válidas");
            body.put("token", repository.createSession(email));
            return ResponseEntity.ok(body);
        }

        // Mismo mensaje si el correo no existe o la clave es incorrecta (no revela cuál falló)
        body.put("valid", false);
        body.put("message", "Credenciales inválidas");
        return ResponseEntity.status(HttpStatus.UNAUTHORIZED).body(body);
    }

    /** Permite crear credenciales para poder probar el login. */
    @PostMapping("/auth/register")
    public ResponseEntity<Map<String, Object>> register(@RequestBody RegisterRequest request) {
        String email = normalize(request.email());
        String password = request.password();

        if (email.isEmpty() || !email.contains("@") || password == null || password.length() < 6) {
            return ResponseEntity.badRequest().body(
                    Map.of("error", "email válido y password de al menos 6 caracteres son obligatorios"));
        }
        if (repository.existsByEmail(email)) {
            return ResponseEntity.status(HttpStatus.CONFLICT).body(
                    Map.of("error", "Ya existen credenciales para ese correo"));
        }

        repository.createCredential(email, encoder.encode(password));
        return ResponseEntity.status(HttpStatus.CREATED).body(
                Map.of("message", "Credenciales creadas", "email", email));
    }

    private String normalize(String email) {
        return email == null ? "" : email.trim().toLowerCase();
    }
}
