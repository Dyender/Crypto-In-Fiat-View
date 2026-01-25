package com.example.cryptoView.controller;

import com.example.cryptoView.dto.PaymentDto;
import com.example.cryptoView.entity.Asset;
import com.example.cryptoView.service.CoinGeckoService;
import com.example.cryptoView.service.ExchangerateService;
import com.example.cryptoView.service.WalletService;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.client.RestTemplate;

import java.util.List;

@RestController
@RequestMapping("/api/wallet")
@RequiredArgsConstructor

public class WalletController {
    private final WalletService walletService;
    private final CoinGeckoService coinGeckoService;

    @GetMapping
    public List<Asset> getAllAssets(){
        return walletService.getAllAssets();
    }

    @GetMapping("/total-fiat")
        public String getTotalBalanceInUsd(){
        List<Asset> assets = walletService.getAllAssets();
        double totalUsd = 0;
        for (Asset asset : assets){
            Double pricePerCoin = coinGeckoService.getPriceUsd(asset.getCurrencyName());

            double assetValue = asset.getAmount().doubleValue() * pricePerCoin;
            totalUsd+=assetValue;
        }
        double usdToRubRate = ExchangerateService.getUsdToRubRate();
        double totalRub = usdToRubRate * totalUsd;
        return String.format("Your portfolio cost is %.3f $, and %.2f RUB", totalUsd, totalRub);
    }

    @PostMapping("/deposite")
    public String deposite(@RequestBody PaymentDto dto){
        walletService.deposit(dto.getCurrency(), dto.getAmount());
        return "Deposit success "+ dto.getAmount() + " " + dto.getCurrency();
    }


    @PostMapping("/reduce")
    public String reduce(@RequestBody PaymentDto dto){
        walletService.reduce(dto.getCurrency(), dto.getAmount());
        return "Reduce success "+ dto.getAmount() + " " + dto.getCurrency();
    }

    @PostMapping("/create")
    public String createCurrency(@RequestBody PaymentDto dto){
        walletService.createCurrency(dto.getCurrency());
        return dto.getCurrency()+" create success";
    }

    @DeleteMapping("/delete")
    public String deleteCurrency(@RequestBody PaymentDto dto){
        walletService.deleteCurrency(dto.getCurrency());
        return dto.getCurrency()+" delete success";
    }

}
