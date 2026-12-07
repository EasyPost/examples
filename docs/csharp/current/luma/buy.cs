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

            EasyPost.Parameters.Luma.Buy parameters = new()
            {
                RulesetName = "ruleset_...",
                PlannedShipDate = "2025-07-18",
                DeliverByDate = "2025-07-20",
            };

            EasyPost.Models.API.Shipment shipment = await client.Shipment.BuyLuma("shp_...", parameters);

            Console.WriteLine(JsonConvert.SerializeObject(shipment, Formatting.Indented));
        }
    }
}
