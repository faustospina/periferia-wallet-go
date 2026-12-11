# Periferia - Digital Wallet

Microservicio desarrollado en Go para la creación y consulta de cuentas y transferencias de dinero entre ellas.

Para el desarrollo utilicé la librería estándar de Go y almacenamiento en memoria. Organicé el proyecto siguiendo una arquitectura hexagonal, separando el dominio, los casos de uso, los puertos y los adaptadores, buscando que el código sea fácil de leer, mantener y probar.

## Ejecución del proyecto

Requiere Go 1.22 o superior.
```bash
go build ./...
go run ./cmd/server
```

El servicio queda disponible en `http://localhost:8080`.

## Ejecución de pruebas
```bash
go test ./...
go test -race ./...
```

Adicionalmente, incluí una colección de Postman en el directorio `postman` para validar los escenarios funcionales, las reglas de negocio y las transferencias concurrentes.

## Decisión técnica

Mi principal prioridad fue garantizar la integridad de los saldos. Para esto utilicé `sync.RWMutex`, permitiendo lecturas concurrentes y manteniendo un bloqueo exclusivo durante las transferencias.

Las operaciones de débito y crédito se realizan sobre copias de las cuentas y únicamente se actualiza el almacenamiento cuando ambas operaciones son exitosas. De esta manera evito modificaciones parciales, saldos negativos y pérdida o duplicación de dinero.

También utilicé tipos propios de dominio y montos enteros en centavos para evitar problemas de precisión.

## Mejoras futuras

Con más tiempo implementaría un endpoint que permita realizar recargas de saldo a una cuenta existente, reutilizando el comportamiento de crédito que ya tenemos en el dominio.

También ampliaría las pruebas unitarias de los casos de uso y los adaptadores, evaluaría el rendimiento bajo cargas mayores y revisaría estrategias de bloqueo más granulares si el volumen de transacciones lo requiere.
