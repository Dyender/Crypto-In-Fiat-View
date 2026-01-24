package com.example.cryptoView.entity;

import jakarta.persistence.*;
import lombok.*;
import java.math.*;
import java.util.UUID;

@Entity
@Table(name = "assets")
@Data
@NoArgsConstructor
@AllArgsConstructor

public class Asset {
    @Id
    @GeneratedValue(strategy = GenerationType.UUID)
    private UUID uuid;

    @Column(name = "currency_name", nullable=false, unique = true)
    private String currencyName;

    @Column(name = "amount", precision = 19, scale = 8)
    private BigDecimal amount;

}
