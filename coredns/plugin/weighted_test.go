package kuadrant

import (
	"context"
	"testing"

	"github.com/coredns/coredns/request"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"sigs.k8s.io/external-dns/endpoint"
)

func TestZone_WeightedAnswers(t *testing.T) {
	targets := []string{"1.1.1.1", "2.2.2.2"}
	tests := []struct {
		name    string
		weights []string
		served  []string
	}{
		{name: "all zero", weights: []string{"0", "0"}, served: targets},
		{name: "all negative", weights: []string{"-1", "-1"}, served: targets},
		{name: "zero and unparsable", weights: []string{"0", "not-a-number"}, served: targets},
		{name: "only the positive weight is served", weights: []string{"0", "5"}, served: []string{"2.2.2.2"}},
		{name: "negative counts as zero", weights: []string{"-1", "5"}, served: []string{"2.2.2.2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			z := NewZone("example.com", "")
			rrs := []dns.RR{}
			for i, weight := range tt.weights {
				assert.NoError(t, z.InsertEndpoint(&endpoint.Endpoint{
					DNSName:          "a.example.com",
					Targets:          []string{targets[i]},
					RecordType:       endpoint.RecordTypeA,
					ProviderSpecific: endpoint.ProviderSpecific{{Name: "weight", Value: weight}},
				}))
				rr, err := dns.NewRR("a.example.com. 0 IN A " + targets[i])
				assert.NoError(t, err)
				rrs = append(rrs, rr)
			}

			served := map[string]bool{}
			for range 100 {
				answer := z.parseWeightedAnswers(context.Background(), request.Request{}, rrs)
				served[answer[0].(*dns.A).A.String()] = true
			}
			got := []string{}
			for target := range served {
				got = append(got, target)
			}
			assert.ElementsMatch(t, tt.served, got)
		})
	}
}
