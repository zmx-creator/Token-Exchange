package com.example.dex.dto;

import lombok.Data;

@Data
public class TokenInfoDTO {
    private String symbol;
    private String name;
    private Integer decimals;
    private String totalSupply;
    private String tokenAddress;
    private String creator;
    private Long createTime;
    private String tokenType;
}
