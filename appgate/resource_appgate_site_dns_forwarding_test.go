package appgate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestSiteNameResolutionKeepsDnsForwardingWithoutDnsServers(t *testing.T) {
	config := map[string]interface{}{
		"name": "test",
		"name_resolution": []interface{}{
			map[string]interface{}{
				"dns_forwarding": []interface{}{
					map[string]interface{}{
						"site_ipv4":          "100.127.10.20",
						"dns_servers":        []interface{}{},
						"allow_destinations": []interface{}{map[string]interface{}{"address": "10.0.0.0", "netmask": 8}},
					},
				},
			},
		},
	}
	d := schema.TestResourceDataRaw(t, resourceAppgateSite().Schema, config)

	nameResolution, err := readSiteNameResolutionFromConfig(Appliance67Version, d.Get("name_resolution").([]interface{}))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(nameResolution)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"siteIpv4":"100.127.10.20"`) {
		t.Fatalf("dnsForwarding with siteIpv4 missing from payload: %s", encoded)
	}
}
