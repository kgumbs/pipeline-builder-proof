package proof;

import java.io.IOException;
import java.sql.Connection;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;

/** DELIBERATELY INSECURE (proof fixture): see README.md. */
public final class OrderLookup {
    private OrderLookup() {}

    /** SQL injection: the order id is concatenated into the query. */
    public static ResultSet findOrder(Connection connection, String orderId) throws SQLException {
        Statement statement = connection.createStatement();
        return statement.executeQuery("SELECT * FROM orders WHERE id = '" + orderId + "'");
    }

    /** Command injection: the host is concatenated into a shell command. */
    public static Process pingCarrier(String host) throws IOException {
        return Runtime.getRuntime().exec("ping -c 1 " + host);
    }
}
