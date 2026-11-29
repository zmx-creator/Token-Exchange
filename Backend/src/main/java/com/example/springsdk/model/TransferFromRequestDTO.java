package com.example.dex.dto;

import lombok.Data;

@Data
public class TransferFromRequestDTO {
    private String spender;
    private String from;
    private String to;
    private String amount;
    private String tokenSymbol;
}
