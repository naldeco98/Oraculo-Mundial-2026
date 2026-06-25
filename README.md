# Oráculo FIFA 2026 - AI Predictor & Monte Carlo Simulator

Este proyecto es un motor de predicciones en tiempo real y simulador del Mundial de Fútbol de la FIFA 2026 escrito en **Go (Golang)** con un panel de control interactivo diseñado en **Vanilla CSS** con estética *glassmorphic*. 

El motor calcula probabilidades utilizando estadísticas históricas y se actualiza en vivo a medida que avanza el torneo, incorporando variables dinámicas como el rendimiento reciente (racha) de los equipos y el sentimiento de las últimas noticias (lesiones, suspensiones, clima del vestuario).

---

## 🎯 Objetivos del Proyecto

1. **Predicciones Científicas en Tiempo Real:** Evaluar los resultados de los partidos utilizando el modelo matemático de distribución de Poisson para calcular los goles esperados ($\lambda$) de cada selección.
2. **Dinámica de Torneo (Momentum):** Actualizar las calificaciones Elo de cada equipo cronológicamente partido tras partido y calcular un índice de forma reciente (basado en los puntos obtenidos en los últimos 3 partidos).
3. **Análisis de Sentimiento de Noticias:** Minar noticias de Google News RSS para cada selección y procesarlas mediante un analizador de lenguaje natural (NLP) basado en palabras clave para detectar lesiones, suspensiones o crisis que afecten el rendimiento.
4. **Simulación Monte Carlo:** Ejecutar simulaciones del torneo restante 10,000 veces para proyectar las probabilidades de cada equipo de alcanzar los Dieciseisavos (R32), Octavos, Cuartos, Semifinal, Final o consagrarse Campeón.
5. **Visualización Interactiva & Responsiva:** Proveer un dashboard moderno tipo aplicación nativa para visualización tanto en escritorio como en teléfonos móviles.

---

## 🚀 Características Clave

* **Calendario y Predicciones en Vivo:** Filtra partidos por *Todos*, *En vivo*, *Próximos* y *Finalizados*. Muestra el porcentaje de victoria/empate y los marcadores exactos más probables.
* **Fixture Mundial Dinámico:** 
  * **Tablas de Posiciones de Grupos:** Muestra las posiciones en tiempo real de los 12 grupos (A al L), ordenadas con los criterios oficiales de desempate de la FIFA.
  * **Llave Eliminatoria:** Un árbol visual responsivo (deslizable en móviles) que se llena automáticamente con los equipos clasificados y muestra el flujo desde Dieciseisavos hasta la Final, incluyendo un podio destacado para el **Campeón**.
* **Simulador H2H (Sandbox):** Permite enfrentar de manera personalizada a dos selecciones cualesquiera del mundial (fase de grupos o eliminación directa) para calcular sus probabilidades estimadas y ver las últimas noticias comparadas de ambas escuadras.
* **Ranking Elo en Vivo:** Una tabla interactiva de las 48 selecciones ordenadas por su Elo actual, mostrando su historial de racha reciente (burbujas V/E/D) y sentimiento de noticias (Alcista, Neutral, Bajista).

---

## 🛠️ Arquitectura del Proyecto

El sistema está dividido en dos capas principales:

### 1. Backend (Go)
* `main.go`: Punto de entrada que inicializa las rutinas de actualización periódica (cada 3 minutos) y levanta el servidor HTTP.
* `api.go`: Cliente HTTP que consume los datos de partidos y selecciones en vivo desde la API pública de `worldcup26.ir`.
* `model.go`: Contiene los modelos de datos principales (`Team`, `Match`, `MatchPrediction`) y las fórmulas matemáticas para actualización de Elo, Poisson y Goles Esperados.
* `news.go`: Scraper de feeds XML RSS de Google News que realiza peticiones controladas (con retraso de 250ms para evitar rate-limits) y puntúa los titulares según diccionarios de keywords de lesiones/fortaleza.
* `simulation.go`: Lógica del simulador Monte Carlo. Ejecuta iteraciones del torneo restante simulando partidos cronológicamente y propagando la clasificación de fases dinámicamente.
* `server.go`: Define los controladores de la API REST (`/api/state`, `/api/matches`, `/api/news`, `/api/predict`) y sirve los archivos estáticos.

### 2. Frontend (HTML / CSS / JS)
* `static/index.html`: Estructura semántica del panel y plantillas de visualización.
* `static/style.css`: Estilos visuales basados en CSS variables, flexbox, CSS grid y diseño responsivo optimizado para móviles (oculta barras de scroll nativas para un desplazamiento más fluido).
* `static/app.js`: Controlador lógico del cliente. Realiza peticiones fetch periódicas de actualización (cada 20 segundos), calcula las tablas de posiciones del mundial en el cliente y renderiza de forma reactiva la llave eliminatoria y las métricas KPI.

---

## 💻 Instrucciones de Ejecución

### Requisitos Previos
* Tener instalado [Go](https://go.dev/dl/) (versión 1.18 o superior).

### Construcción y Compilación
Para compilar el proyecto y generar el binario ejecutable local, ejecuta en tu terminal:
```bash
go build -o oracle_app
```

### Ejecutar el Servidor
Una vez compilado, puedes iniciar el servidor con el siguiente comando:
```bash
./oracle_app
```

El servidor comenzará a consumir la API de la copa del mundo, actualizará el estado y correrá las 10,000 simulaciones iniciales. Verás un log como el siguiente:
```text
Initializing FIFA World Cup 2026 Prediction Oracle...
Updating application state from API...
Running Monte Carlo tournament simulation (10,000 iterations)...
Simulation completed successfully.
State updated successfully. 104 matches, 48 teams.
Prediction dashboard running at: http://localhost:8080
Press Ctrl+C to exit.
```

Abre tu navegador e ingresa a **`http://localhost:8080`** para interactuar con la aplicación.
