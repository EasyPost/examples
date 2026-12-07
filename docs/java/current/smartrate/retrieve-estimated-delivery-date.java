package shipments;

import com.easypost.exception.EasyPostException;
import com.easypost.model.EstimatedDeliveryDate;
import com.easypost.service.EasyPostClient;

import java.util.List;

public class RetrieveEstimatedDeliveryDate {
    public static void main(String[] args) throws EasyPostException {
        EasyPostClient client = new EasyPostClient("EASYPOST_API_KEY");

        List<EstimatedDeliveryDate> estimatedDeliveryDates = client.shipment
                .retrieveEstimatedDeliveryDate("shp_...", "YYYY-MM-DD");

        System.out.println(estimatedDeliveryDates);
    }
}
