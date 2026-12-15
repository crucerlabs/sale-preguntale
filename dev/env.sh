# Valores de desarrollo. No protegen nada real: los de producción los da SALE y van en el servidor, nunca aquí.
export SALE_MODULE_SECRET="whsec_c2VjcmV0by1wdWJsaWNvLWRlLWRlc2Fycm9sbG8="
export SALE_CORE_URL=http://localhost:8781
export SALE_ORIGIN=http://localhost:8781 SALE_COBROS_ORIGIN=http://localhost:8781 SALE_NEGOCIO_ORIGIN=http://localhost:8781
# Cada módulo con su base: las migraciones de uno no cuentan en otro.
MODULE_ID=${MODULE_ID:-$(sed -n 's/.*"id": *"\([a-z]*\)".*/\1/p' sale.module.json)}
export MODULE_DATABASE_URL="postgres://modulo:dev@127.0.0.1:54339/modulo_$MODULE_ID?sslmode=disable"
export MODULE_TEST_DATABASE_URL="$MODULE_DATABASE_URL"
# En Linux, Docker no alcanza el 127.0.0.1 de la computadora.
case "$(uname)" in Linux) export MODULE_ADDR=:8782 ;; *) export MODULE_ADDR=127.0.0.1:8782 ;; esac
