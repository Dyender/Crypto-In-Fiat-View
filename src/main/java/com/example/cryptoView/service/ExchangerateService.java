package com.example.cryptoView.service;

import lombok.RequiredArgsConstructor;
import org.springframework.boot.jackson.autoconfigure.JacksonProperties;
import org.springframework.stereotype.Service;
import org.springframework.web.client.RestTemplate;
import tools.jackson.databind.JsonNode;

@Service
@RequiredArgsConstructor
public class ExchangerateService {
    private static final RestTemplate restTemplate = new RestTemplate();
    public static Double getUsdToRubRate(){
        String url = "https://api.exchangerate-api.com/v4/latest/USD";
        JsonNode root = restTemplate.getForObject(url, JsonNode.class);
        try{
            return root.path("rates").path("RUB").asDouble();
        }catch (Exception e){
            return 0.0;
        }

    }
}
