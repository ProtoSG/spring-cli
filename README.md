# spring-cli

CLI interactivo para crear proyectos Spring Boot desde la terminal usando [start.spring.io](https://start.spring.io/).

## Instalación

### Binarios pre-compilados

Descarga la versión más reciente desde [releases](https://github.com/pogo/spring-cli/releases).

### Con Go

```bash
go install github.com/pogo/spring-cli@latest
```

## Uso

### Nuevo proyecto

```bash
spring-cli new myapp
```

Iniciará un wizard interactivo para configurar el proyecto.

### Inicializar en directorio actual

```bash
spring-cli init
```

### Listar dependencias disponibles

```bash
spring-cli deps
```

Busca dependencias por nombre o ID:

```bash
spring-cli deps --search web
```

## Modo no-interactivo

Puedes omitir el wizard pasando todos los parámetros por línea de comandos:

```bash
spring-cli new myapp \
  --group-id com.example \
  --artifact-id myapp \
  --language java \
  --boot-version 3.4.1 \
  --java-version 21 \
  --deps web,data-jpa,lombok \
  --output myapp
```

### Flags disponibles

| Flag | Descripción |
|------|-------------|
| `--type` | Tipo de proyecto (maven-project, gradle-project, gradle-project-kotlin) |
| `--language` | Lenguaje (java, kotlin, groovy) |
| `--boot-version` | Versión de Spring Boot |
| `--group-id` | Group ID del proyecto |
| `--artifact-id` | Artifact ID del proyecto |
| `--name` | Nombre del proyecto |
| `--description` | Descripción del proyecto |
| `--package-name` | Nombre del paquete base |
| `--packaging` | Packaging (jar, war) |
| `--java-version` | Versión de Java |
| `--deps` | Dependencias separadas por coma |
| `--output, -o` | Directorio de salida |
| `--yes, -y` | Saltar confirmación |
| `--force, -f` | Sobrescribir directorio existente |
| `--no-cache` | No usar cache de metadata |
| `--snapshots, -S` | Incluir versiones SNAPSHOT y RC |

## License

MIT
