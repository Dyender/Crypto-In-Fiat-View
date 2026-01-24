package com.example.cryptoView.dto;

import lombok.Data;

import java.math.BigDecimal;

@Data
public class PaymentDto {
    private String currency;
    private BigDecimal amount;
}
