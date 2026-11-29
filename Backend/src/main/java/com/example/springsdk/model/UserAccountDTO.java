package com.example.dex.dto;

import lombok.Data;
import java.util.Map;

@Data
public class UserAccountDTO {
    private String userId;
    private String password;
    private String authority;
    private Map<String, String> balances;
    private Map<String, Map<String, String>> allowances;
}
