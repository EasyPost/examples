package shipments;

import com.easypost.exception.EasyPostException;
import com.easypost.model.RecommendShipDateForShipmentResult;
import com.easypost.service.EasyPostClient;

import java.util.List;

public class RetrieveRecommendShipDate {
    public static void main(String[] args) throws EasyPostException {
        EasyPostClient client = new EasyPostClient("EASYPOST_API_KEY");

        List<RecommendShipDateForShipmentResult> rates = client.shipment
                .recommendShipDate("shp_...", "YYYY-MM-DD");

        System.out.println(rates);
    }
}
