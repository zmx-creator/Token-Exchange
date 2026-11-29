package com.example.springsdk;

import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;

@SpringBootTest
class SpringSdkApplicationTests {

    @Test
    void contextLoads() {
    }

    @Test
    void testApplicationStarts() {
        SpringSdkApplication.main(new String[]{});
    }
}
