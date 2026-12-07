package endshipper;

import com.easypost.exception.EasyPostException;
import com.easypost.model.Shipment;
import com.easypost.service.EasyPostClient;

import java.util.HashMap;

public class Buy {
    public static void main(String[] args) throws EasyPostException {
        EasyPostClient client = new EasyPostClient("EASYPOST_API_KEY");

        // Or use the shipment returned by Create a Shipment
        HashMap<String, Object> toAddress = new HashMap<String, Object>();
        toAddress.put("id", "adr_...");

        HashMap<String, Object> fromAddress = new HashMap<String, Object>();
        fromAddress.put("id", "adr_...");

        HashMap<String, Object> parcel = new HashMap<String, Object>();
        parcel.put("id", "prcl_...");

        HashMap<String, Object> shipmentParams = new HashMap<String, Object>();
        shipmentParams.put("to_address", toAddress);
        shipmentParams.put("from_address", fromAddress);
        shipmentParams.put("parcel", parcel);

        Shipment shipment = client.shipment.create(shipmentParams);

        // Create already returns rates, so buy from that response without a retrieve
        HashMap<String, Object> params = new HashMap<String, Object>();
        params.put("rate", shipment.lowestRate());
        params.put("end_shipper_id", "es_...");

        Shipment boughtShipment = client.shipment.buy(shipment.getId(), params);

        System.out.println(boughtShipment);
    }
}
