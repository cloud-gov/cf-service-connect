package service

import (
	"fmt"

	"github.com/cloud-gov/cf-service-connect/launcher"
	"github.com/cloud-gov/cf-service-connect/models"
)

type oracle struct{}

func (o oracle) Match(si models.ServiceInstance) bool {
	return si.ContainsTerms("oracle")
}

func (o oracle) Launch(localPort int, creds models.Credentials) error {
	return launcher.StartShell("sqlcl", []string{
		fmt.Sprintf("%s/%s@(DESCRIPTION=(ADDRESS=(PROTOCOL=TCPS)(HOST=localhost)(PORT=%d))(CONNECT_DATA=(SID=ORCL)))", creds.GetUsername(), creds.GetPassword(), localPort),
	})
}

// Oracle is the service singleton.
var Oracle = oracle{}
