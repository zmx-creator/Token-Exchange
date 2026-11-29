package com.example.dex.dto;

import lombok.Data;
import java.util.Map;

@Data
public class LiquidityPoolDTO {
    private String TokenA;
    private String TokenB;
    private String TokenAReserve;
    private String TokenBReserve;
    private String lpTotalSupply;
    private String feeRate;
    private String newPrice;
    private Long lastUpdateTime;
    private String creator;
    private String address;
    private String maxSlippage;
    private Map<String, String> liquidityProvider;
}
