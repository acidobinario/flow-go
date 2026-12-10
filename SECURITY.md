# Política de seguridad

## Reportar una vulnerabilidad

Reporta las vulnerabilidades en privado a través de GitHub:
**Security → Report a vulnerability** en este repositorio. No abras un issue
público.

Incluye qué encontraste, cómo reproducirlo y la versión afectada. Vas a
recibir respuesta dentro de 7 días, y un arreglo o un plan dentro de 30.

## Versiones soportadas

Solo la última versión publicada recibe arreglos de seguridad.

## Qué hace esta biblioteca para mantenerse segura

- **Firma**: cada request se firma con HMAC-SHA256 usando tu secret key. La
  llave nunca sale del proceso y nunca se le envía a Flow.
- **Sin secretos en los errores**: los GET llevan la API key y la firma en la
  URL. A los errores de transporte se les quita el query string antes de
  devolverlos, así que se pueden registrar en logs sin riesgo.
- **No se confía en los callbacks**: los callbacks de Flow no vienen firmados.
  Los handlers leen solo el token y consultan el estado real en la API de Flow.
- **Entrada acotada**: las respuestas de Flow se leen hasta 8 MiB, y el cuerpo
  de los callbacks hasta 64 KiB.
- **Sin dependencias**: solo biblioteca estándar, así que no entra código de
  terceros a tu build.
- **Pipeline**: los tests corren con el detector de race conditions y 100% de
  cobertura, junto con fuzzing, golangci-lint (con gosec), govulncheck y
  gitleaks. Cada GitHub Action está fijada a un SHA de commit, y Dependabot
  las mantiene al día.
