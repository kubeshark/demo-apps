package telco

import "github.com/kubeshark/demo-apps/internal/flowrun"

func (f *Flow) Filters() []flowrun.Filter {
	return []flowrun.Filter{
		{Variant: flowrun.OK, Title: "Every hop of the flow", KFL: `"{namespace}" in namespaces && (dst.service.name == "{release}-telco-diameter-sctp" || dst.service.name == "{release}-diameter-sctp-server")`},
		{Variant: flowrun.OK, Title: "Gateway to telco", KFL: `http && dst.service.name == "{release}-telco-diameter-sctp"`},
		{Variant: flowrun.OK, Title: "Diameter exchanges", KFL: `diameter && "{namespace}" in namespaces`},
		{Variant: flowrun.OK, Title: "SCTP associations", KFL: `sctp && "{namespace}" in namespaces`},
		{Variant: flowrun.Slow, Title: "Charges slowed by the held answer", KFL: `http && dst.service.name == "{release}-telco-diameter-sctp" && elapsed_time > 1500000`},
		{Variant: flowrun.Error, Title: "Telco answering 502", KFL: `http && dst.service.name == "{release}-telco-diameter-sctp" && status_code == 502`},
	}
}
