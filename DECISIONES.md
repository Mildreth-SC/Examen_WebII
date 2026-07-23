# DECISIONES (CP1) — máximo 10 líneas

1.  **Entidades Identificadas**: `Cliente`, `Juguete`, `Pedido`.
2.  **Cliente**: La pantalla de creación de pedidos (02-crear.png) permite seleccionar un cliente, lo que justifica la entidad `Cliente` con sus datos personales.
3.  **Juguete**: La misma pantalla de creación muestra una selección de juguetes, implicando una entidad `Juguete` con su catálogo (nombre, precio, stock).
4.  **Pedido**: Las tres pantallas giran en torno al `Pedido`. La de listado (01-listado.png) y detalle (03-detalle.png) muestran información de pedidos existentes.
5.  **Relaciones**: Un `Pedido` necesita un `ClienteID` y un `JugueteID` como claves foráneas. Esto se ve en la pantalla de creación, donde se asocian un cliente y un juguete para registrar una transacción (pedido).
