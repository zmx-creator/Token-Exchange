package com.example.dex.dto;

import lombok.Data;

@Data
public class TransferRequestDTO {
    private String from;
    private String to;
    private String amount;
    private String tokenSymbol;
}
