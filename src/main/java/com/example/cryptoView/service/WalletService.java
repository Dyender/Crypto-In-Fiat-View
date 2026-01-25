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

    public void createCurrency(String currencyName){
        if(assetRepository.findByCurrencyName(currencyName).isPresent()){
            throw  new RuntimeException(currencyName+" currency is already exists");
        }

        Asset asset = new Asset();
        asset.setCurrencyName(currencyName);
        asset.setAmount(BigDecimal.ZERO);
        assetRepository.save(asset);
    }

    @Transactional
    public void deleteCurrency(String currencyName){
        Asset asset = assetRepository.findByCurrencyName(currencyName)
                .orElseThrow(() -> new RuntimeException(currencyName + " is not exists"));
        assetRepository.delete(asset);
    }

    @Transactional
    public void deposit(String currencyName, BigDecimal amount){
        Asset asset = assetRepository.findByCurrencyName(currencyName)
                .orElseThrow(() -> new RuntimeException(currencyName + " is not exists"));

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
