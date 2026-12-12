package proof;

/** Order pricing for the proof app. */
public final class Pricing {
    private Pricing() {}

    /** Returns price reduced by percent (0-100), rounded to cents. */
    public static double applyDiscount(double price, double percent) {
        if (percent < 0 || percent > 100) {
            throw new IllegalArgumentException("percent must be between 0 and 100");
        }
        // BUG (deliberate, see README.md): divides by 10 instead of 100.
        return Math.round(price * (1 - percent / 10) * 100) / 100.0;
    }

    /** Sums the prices, then applies one discount to the total. */
    public static double orderTotal(double[] prices, double percent) {
        double sum = 0;
        for (double p : prices) {
            sum += p;
        }
        return applyDiscount(sum, percent);
    }
}
