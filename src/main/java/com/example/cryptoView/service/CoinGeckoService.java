package com.example.cryptoView.service;

import lombok.RequiredArgsConstructor;
import org.springframework.boot.jackson.autoconfigure.JacksonProperties;
import org.springframework.stereotype.Service;
import org.springframework.web.client.RestTemplate;
import tools.jackson.databind.JsonNode;

import java.util.*;

@Service
@RequiredArgsConstructor
public class CoinGeckoService {
    private final RestTemplate restTemplate = new RestTemplate();

    public double getPriceUsd(String curTicker){
        String coinId = convertTickerToId(curTicker);
        String url = "https://api.coingecko.com/api/v3/simple/price?ids="+ coinId +"&vs_currencies=usd";
        JsonNode root = restTemplate.getForObject(url, JsonNode.class);
        return root.path(coinId).path("usd").asDouble(0);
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
