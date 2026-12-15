# Propina

Tus clientes eligen cuánta propina dejar antes de pagar su cuenta.

Es un módulo de [SALE](https://github.com/sale-mx/sale-modulo): se enciende en SALE Negocio y aparece cuando tus clientes escanean tu QR para pagar con CoDi.

| Quien paga                                 | Tu equipo, en SALE Cobros                  | Tú, en SALE Negocio                              |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------------ |
| ![Elige la propina.](capturas/cliente.png) | ![Escribe la cuenta.](capturas/equipo.png) | ![Elige los porcentajes.](capturas/comercio.png) |

## Qué guarda

- Los porcentajes que ofrece cada comercio
- Cuenta y propina de cada pago, sin datos de quien pagó

## Para desarrollarlo

Necesitas Docker, Go, Node y pnpm. Corre `make dev` y abre http://localhost:8780: ahí pagas con el banco simulado. Los demás comandos están en el `Makefile`.

## Licencia

[MIT](LICENSE).
