E-commerce API - Proyecto final de Programación Orientada a Objetos
Estudiante: Vanessa Condoy

¿De qué trata el proyecto?

Para este proyecto final, decidí llevar mi sistema de E-commerce (que inicié en los Autónomos 1 y 2) al siguiente nivel. El objetivo principal fue transformar mi código de consola en una API REST funcional, demostrando cómo los conceptos de la POO se aplican en la creación de microservicios reales

Principales Funcionalidades (8 Servicios Web)

El sistema implementa 8 servicios web diferentes para gestionar la tienda:

1.  Listar productos (GET):Devuelve todos los productos registrados en formato JSON
2.  Registrar producto (POST):Permite crear un nuevo producto validando que el precio y cantidad sean correctos
3.  Buscar producto (GET):Consulta un producto específico por su ID
4.  Actualizar producto (PUT):Modifica el precio de un producto existente
5.  Eliminar producto (DELETE):Remueve un producto del sistema
6.  Registrar cliente (POST):Permite ingresar los datos de un nuevo cliente
7.  Listar clientes (GET):Muestra todos los clientes registrados
8.  Registrar pedido (POST):Registra una compra y calcula automáticamente la factura aplicando el IVA

Decisiones de diseño

-Uso de Go y JSON: Decidí usar Go para el backend porque es un lenguaje muy rápido. Para la comunicación, implementé la serialización en JSON, ya que es el estándar de la industria que permite que este sistema se conecte en el futuro con una página web en React o una aplicación móvil

-Concurrencia con Canales (Channels): Como vimos en las últimas clases, agregué una Goroutine que trabaja con un Canal (chan string). Lo usé para manejar los logs de auditoría en segundo plano, evitando que el servidor se bloquee mientras atiende los pedidos de los usuarios

-Mantener la Encapsulación: Reutilicé la estructura Producto de mi Autónomo 2. Aunque ahora los datos llegan por la URL, el sistema sigue validando todo a través de mis métodos para evitar que ingresen precios o cantidades negativas

Implicaciones y limitaciones

-Limitación: Al no haber visto bases de datos (SQL) en la materia, el sistema procesa y calcula todo en memoria (RAM). Esto significa que los datos de la factura no se guardan si se apaga el servidor

-Implicación: A pesar de no tener base de datos, la arquitectura está lista para producción. Gracias a que uso interfaces HTTP estándar, un frontend podría consumir mis servicios (/api/productos) de forma inmediata y segura

Prueba del sistema

1. Ejecutar el archivo main.go en la terminal con el comando¨go run main. go¨
2. El servidor correrá en el puerto 8080.
3. Abrir el navegador y entrar a: http://localhost:8080 
4. Se visualizará inmediatamente la respuesta en formato JSON:
   {"nombre":"Laptop Lenovo","precio":600,"cantidad":10}
5.  **Prueba completa (Postman):** Utilizar herramientas como Postman para probar los 8 servicios enviando peticiones POST, PUT y DELETE a las rutas correspondientes

Visualización del Futuro (Proyección)

A futuro, se proyecta que este backend en Go se integre con tecnologías como **Realidad Aumentada (AR)** para visualizar productos en 3D, e **Inteligencia Artificial** para asistentes de compras personalizados. Esto reduciría las devoluciones y mejoraría la experiencia de compra en la sociedad

