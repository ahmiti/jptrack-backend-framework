# JPTRACK Backend Framework

Framework backend Go production-ready pour les microservices JPTRACK.

## Stack
- **Go 1.24**
- **chi** - Routeur HTTP léger
- **zerolog** - Logging structuré JSON
- **viper** - Configuration YAML + ENV
- **cobra** - CLI multi-mode
- **Prometheus** - Métriques
- **Redis** - Cache
- **Kafka** - Event streaming
- **ScyllaDB** - Base de données principale

## Modes d'exécution
- `api` - Serveur HTTP REST
- `worker` - Traitement de jobs asynchrones
- `scheduler` - Tâches planifiées
- `consumer` - Consommation Kafka

## Structure