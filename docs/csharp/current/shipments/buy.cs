using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using EasyPost;
using Newtonsoft.Json;

namespace EasyPostExamples
{
    public class Examples
    {
        public static async Task Main()
        {
            var client = new EasyPost.Client(new EasyPost.ClientConfiguration("EASYPOST_API_KEY"));

            // Or use the shipment returned by Create a Shipment
            EasyPost.Parameters.Shipment.Create shipmentParameters = new()
            {
                ToAddress = new EasyPost.Parameters.Address.Create
                {
                    Id = "adr_..."
                },
                FromAddress = new EasyPost.Parameters.Address.Create
                {
                    Id = "adr_..."
                },
                Parcel = new EasyPost.Parameters.Parcel.Create
                {
                    Id = "prcl_..."
                }
            };

            EasyPost.Models.API.Shipment shipment = await client.Shipment.Create(shipmentParameters);

            // Create already returns rates, so buy from that response without a retrieve
            EasyPost.Models.API.Rate rate = shipment.LowestRate();

            EasyPost.Parameters.Shipment.Buy parameters = new(rate)
            {
                InsuranceValue = "249.99",
            };

            EasyPost.Models.API.Shipment boughtShipment = await client.Shipment.Buy(shipment.Id, parameters);

            Console.WriteLine(JsonConvert.SerializeObject(boughtShipment, Formatting.Indented));
        }
    }
}
