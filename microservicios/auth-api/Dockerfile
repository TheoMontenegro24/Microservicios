# ---------- Etapa 1: compilar con Maven ----------
FROM eclipse-temurin:17-jdk AS build
WORKDIR /build

# Instalar Maven dentro de la imagen del JDK
RUN apt-get update \
    && apt-get install -y --no-install-recommends maven \
    && rm -rf /var/lib/apt/lists/*

# Primero el pom.xml: las dependencias quedan en caché si no cambia
COPY pom.xml .
RUN mvn -B dependency:go-offline

COPY src ./src
RUN mvn -B package -DskipTests && ls -l target

# ---------- Etapa 2: imagen final solo con JRE ----------
FROM eclipse-temurin:17-jre
WORKDIR /app

RUN useradd --system --create-home app \
    && mkdir /data \
    && chown app:app /data

COPY --from=build /build/target/*.jar app.jar
USER app

ENV DB_PATH=/data/auth.db \
    JAVA_TOOL_OPTIONS="-XX:MaxRAMPercentage=70"

EXPOSE 8001

ENTRYPOINT ["java", "-jar", "app.jar"]