package proof;

import org.apache.logging.log4j.LogManager;
import org.apache.logging.log4j.Logger;

/** Writes audit lines (uses the vulnerable log4j-core). */
public final class AuditLog {
    private static final Logger LOG = LogManager.getLogger(AuditLog.class);

    private AuditLog() {}

    public static void orderPriced() {
        LOG.info("order priced");
    }
}
