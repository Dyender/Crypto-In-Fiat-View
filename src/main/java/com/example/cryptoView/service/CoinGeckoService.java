package com.example.cryptoView.service;

import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.web.client.RestTemplate;
import java.util.*;

@Service
@RequiredArgsConstructor
public class CoinGeckoService {
    private final RestTemplate restTemplate = new RestTemplate();

    public double getPriceUsd(String curTicker){
        String coinId = convertTickerToId(curTicker);
        String url = "https://api.coingecko.com/api/v3/simple/price?ids="+ coinId +"&vs_currencies=usd";
        try {
            Map<String, Object> response = restTemplate.getForObject(url, Map.class);


            if (response == null || response.get(coinId) == null) {
                return 0.0;
            }

            Map<String, Object> priceMap = (Map<String, Object>) response.get(coinId);


            Object priceObj = priceMap.get("usd");
            if (priceObj == null) {
                return 0.0;
            }

            if (priceObj instanceof Integer) {
                return ((Integer) priceObj).doubleValue();
            }
            return (Double) priceObj;

        } catch (Exception e) {
            e.printStackTrace();
            return 0.0;
    }
    }

    private String convertTickerToId(String ticker){
        switch (ticker.toUpperCase()){
            case "BTC": return "bitcoin";
            case "ETH": return "ethereum";
            case "USDT": return "tether";
            default: return "bitcoin";
        }
    }
}
