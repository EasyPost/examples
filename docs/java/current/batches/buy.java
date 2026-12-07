package batches;

import com.easypost.exception.EasyPostException;
import com.easypost.model.Batch;
import com.easypost.service.EasyPostClient;

public class Buy {
    public static void main(String[] args) throws EasyPostException {
        EasyPostClient client = new EasyPostClient("EASYPOST_API_KEY");

        // Buy only after the batch state is created (a webhook Event is sent then)
        Batch batch = client.batch.buy("batch_...");

        System.out.println(batch);
    }
}
