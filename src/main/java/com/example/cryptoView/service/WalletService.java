package com.example.cryptoView.service;

import com.example.cryptoView.entity.Asset;
import com.example.cryptoView.repository.AssetRepository;
import jakarta.transaction.Transactional;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.math.BigDecimal;
import java.util.List;

@Service
@RequiredArgsConstructor

public class WalletService {
    private final AssetRepository assetRepository;

    public List<Asset> getAllAssets(){
        return assetRepository.findAll();
    }

    @Transactional
    public void deposit(String currencyName, BigDecimal amount){
        Asset asset = assetRepository.findByCurrencyName(currencyName)
                .orElse(new Asset(null, currencyName, BigDecimal.ZERO));

        BigDecimal balance = asset.getAmount().add(amount);
        asset.setAmount(balance);

        assetRepository.save(asset);

    }

    @Transactional
    public void reduce(String currencyName, BigDecimal amount){
        Asset asset = assetRepository.findByCurrencyName(currencyName)
                .orElseThrow(() -> new RuntimeException("No this currency wallet"));

        if(asset.getAmount().compareTo(amount)<0){
            asset.setAmount(BigDecimal.ZERO);
        }
        else{
            BigDecimal balance = asset.getAmount().subtract(amount);
            asset.setAmount(balance);

        }
        assetRepository.save(asset);
    }

}
