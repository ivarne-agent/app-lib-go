#nullable enable
using System;
using System.Collections.Generic;
using System.ComponentModel.DataAnnotations;
using System.Text.Json.Serialization;
using System.Xml.Serialization;
using Microsoft.AspNetCore.Mvc.ModelBinding;
using Newtonsoft.Json;

namespace Altinn.App.Models.skjema
{
    [XmlRoot(ElementName = "skjema")]
    public class skjema
    {
        [XmlElement("navn", Order = 1)] [JsonProperty("navn")] [JsonPropertyName("navn")]
        public string? navn { get; set; }

        [XmlElement("etternavn", Order = 2)] [JsonProperty("etternavn")] [JsonPropertyName("etternavn")]
        public string? etternavn { get; set; }

        [XmlElement("alder", Order = 3)] [JsonProperty("alder")] [JsonPropertyName("alder")]
        public long? alder { get; set; }

        [XmlElement("harKommentar", Order = 4)] [JsonProperty("harKommentar")] [JsonPropertyName("harKommentar")]
        public string? harKommentar { get; set; }

        [XmlElement("kommentar", Order = 5)] [JsonProperty("kommentar")] [JsonPropertyName("kommentar")]
        public string? kommentar { get; set; }

        [XmlElement("fulltNavn", Order = 6)] [JsonProperty("fulltNavn")] [JsonPropertyName("fulltNavn")]
        public string? fulltNavn { get; set; }

        [XmlElement("initialer", Order = 7)] [JsonProperty("initialer")] [JsonPropertyName("initialer")]
        public string? initialer { get; set; }

        [XmlElement("eier", Order = 8)] [JsonProperty("eier")] [JsonPropertyName("eier")]
        public string? eier { get; set; }

        [XmlElement("antallTotalt", Order = 9)] [JsonProperty("antallTotalt")] [JsonPropertyName("antallTotalt")]
        public long? antallTotalt { get; set; }

        [XmlElement("varer", Order = 10)] [JsonProperty("varer")] [JsonPropertyName("varer")]
        public List<vare>? varer { get; set; }
    }

    public class vare
    {
        [XmlAttribute("altinnRowId")]
        [JsonPropertyName("altinnRowId")]
        [System.Text.Json.Serialization.JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingDefault)]
        [Newtonsoft.Json.JsonIgnore]
        public Guid AltinnRowId { get; set; }

        public bool ShouldSerializeAltinnRowId() => AltinnRowId != default;

        [XmlElement("navn", Order = 1)] [JsonProperty("navn")] [JsonPropertyName("navn")]
        public string? navn { get; set; }

        [XmlElement("antall", Order = 2)] [JsonProperty("antall")] [JsonPropertyName("antall")]
        public long? antall { get; set; }
    }
}
