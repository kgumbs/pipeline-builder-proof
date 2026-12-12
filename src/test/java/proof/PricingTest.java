package proof;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import org.junit.jupiter.api.Test;

class PricingTest {
    @Test
    void tenPercentOff() {
        assertEquals(180.0, Pricing.applyDiscount(200.0, 10), 0.001);
    }

    @Test
    void noDiscount() {
        assertEquals(19.99, Pricing.applyDiscount(19.99, 0), 0.001);
    }

    @Test
    void orderTotalWithDiscount() {
        assertEquals(75.0, Pricing.orderTotal(new double[] {50.0, 50.0}, 25), 0.001);
    }

    @Test
    void rejectsBadPercent() {
        assertThrows(IllegalArgumentException.class, () -> Pricing.applyDiscount(10.0, 150));
    }
}
