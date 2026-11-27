package com.example.auth;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.CommandLineRunner;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Component;

/** Crea un usuario de prueba la primera vez que arranca el servicio. */
@Component
public class DataInitializer implements CommandLineRunner {

    private final AuthRepository repository;
    private final PasswordEncoder encoder;
    private final String seedEmail;
    private final String seedPassword;

    public DataInitializer(AuthRepository repository,
                           PasswordEncoder encoder,
                           @Value("${app.seed.email}") String seedEmail,
                           @Value("${app.seed.password}") String seedPassword) {
        this.repository = repository;
        this.encoder = encoder;
        this.seedEmail = seedEmail;
        this.seedPassword = seedPassword;
    }

    @Override
    public void run(String... args) {
        if (!repository.existsByEmail(seedEmail)) {
            repository.createCredential(seedEmail, encoder.encode(seedPassword));
            System.out.println("Usuario de prueba creado: " + seedEmail);
        }
    }
}
