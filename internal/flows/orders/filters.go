package orders

import "github.com/kubeshark/demo-apps/internal/flowrun"

func (f *Flow) Filters() []flowrun.Filter {
	return []flowrun.Filter{
		{Variant: flowrun.OK, Title: "Every hop of the flow", KFL: `"{namespace}" in namespaces && (dst.service.name == "{release}-orders-postgres-kafka" || dst.service.name == "{release}-postgresql" || dst.service.name == "{release}-kafka" || dst.service.name == "{release}-rabbitmq-amqp")`},
		{Variant: flowrun.OK, Title: "Gateway to orders", KFL: `http && dst.service.name == "{release}-orders-postgres-kafka"`},
		{Variant: flowrun.OK, Title: "Order rows in PostgreSQL", KFL: `postgresql && src.pod.name.startsWith("{release}-orders-postgres-kafka")`},
		{Variant: flowrun.OK, Title: "Kafka produce and fetch", KFL: `kafka && dst.service.name == "{release}-kafka"`},
		{Variant: flowrun.OK, Title: "RabbitMQ relay", KFL: `amqp && dst.service.name == "{release}-rabbitmq-amqp"`},
		{Variant: flowrun.Slow, Title: "The 2s query", KFL: `postgresql && src.pod.name.startsWith("{release}-orders-postgres-kafka") && postgresql_query.contains("pg_sleep")`},
		{Variant: flowrun.Error, Title: "CHECK constraint violation", KFL: `postgresql && src.pod.name.startsWith("{release}-orders-postgres-kafka") && postgresql_error_code == "23514"`},
		{Variant: flowrun.Error, Title: "Orders answering 422", KFL: `http && dst.service.name == "{release}-orders-postgres-kafka" && status_code == 422`},
	}
}
