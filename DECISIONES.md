# DECISIONES (CP1) — máximo 10 líneas
# DECISIONES (CP1) — máximo 10 líneas

Responda: ¿qué entidades identificó en las pantallas y por qué se relacionan
así? Sea concreto: qué vio en cada pantalla que lo llevó a cada campo y a
cada clave foránea.
1. En `01-listado.png` veo el catálogo: Juguete con nombre, precio, stock y estado → entidad `Juguete`.
2. En `02-crear.png` elijo Cliente (nombre/cédula), Juguete, Cantidad y Total (con 10% desde 5 uds) → nace el `Pedido`.
3. En `03-detalle.png` cada fila muestra Cliente, Juguete, Cant., Total, Estado (PENDIENTE/ENTREGADO/CANCELADO).
4. Relación: `Pedido` guarda `ClienteID` y `JugueteID` (FK) porque un pedido siempre pertenece a un cliente y a un juguete.
5. Campos de `Cliente` (Nombre, Cedula, Telefono) salen del selector “+ Nuevo cliente” / ficha del cliente en crear.
