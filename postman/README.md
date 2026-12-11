# Postman: Periferia Wallet

## Importar y ejecutar

1. Inicia el servicio en el puerto 8080 con `go run ./cmd/server`.
2. Importa `Periferia-Wallet.postman_collection.json` y `Local.postman_environment.json` en Postman.
3. Selecciona el entorno **Periferia Wallet Local**.
4. Abre la colección y elige **Run collection**. Conserva el orden de las carpetas y solicitudes.

La colección crea todas las cuentas necesarias y captura los identificadores en variables de colección. Puede ejecutarse varias veces sin reiniciar el servidor; cada ejecución usa cuentas nuevas.

## Cobertura

Incluye creación, consultas, transferencias exitosas y rechazadas, atomicidad, overflow de `int64`, contrato HTTP y concurrencia. Las pruebas de concurrencia envían 100 solicitudes con `pm.sendRequest` sin esperar cada respuesta de manera secuencial.

## Limitación de concurrencia

Postman y su Collection Runner dependen de la implementación del sandbox y del agente usado. El lote se lanza de manera asíncrona, pero la cantidad de solicitudes realmente simultáneas puede estar limitada por el entorno de Postman o el sistema operativo. Por ello esta prueba complementa, pero no reemplaza, `go test -race ./...`.

La solicitud **07.04** se repite automáticamente, hasta 100 veces, mientras los callbacks asíncronos siguen en curso. Si no concluyen dentro de ese límite, las validaciones fallarán de forma explícita. El script registra errores de conexión y estados inesperados en variables de colección.

No contiene secretos ni credenciales.
