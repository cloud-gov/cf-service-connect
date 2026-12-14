package service

import (
	"testing"

	"github.com/cloud-gov/cf-service-connect/models"
	"github.com/stretchr/testify/assert"
)

type oracleMatchTest struct {
	serviceName string
	planName    string
	expected    bool
}

func TestOracleMatch(t *testing.T) {
	tests := []oracleMatchTest{
		{
			"oracle",
			"shared",
			true,
		},
		{
			"aws",
			"rds",
			false,
		},
		{
			"mysql",
			"shared",
			false,
		},
	}

	for _, test := range tests {
		serviceInstance := models.ServiceInstance{
			Service: test.serviceName,
			Plan:    test.planName,
		}
		result := Oracle.Match(serviceInstance)
		assert.Equal(t, result, test.expected)
	}
}
