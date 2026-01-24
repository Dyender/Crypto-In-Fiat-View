package com.example.cryptoView.repository;

import com.example.cryptoView.entity.Asset;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.Optional;
import java.util.UUID;

public interface AssetRepository extends JpaRepository<Asset, UUID> {
    Optional<Asset> findByCurrencyName(String currencyName);
}
