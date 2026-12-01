-- Cambiar el correo envía un código al correo NUEVO con el propósito 'cambiar_correo'.
-- La 0058 creó el flujo pero no agregó ese propósito a la lista permitida de codigos_otp,
-- así que la base rechazaba el código (lo detectó la prueba TestCambioDeCorreoYNoFuiYo).
ALTER TABLE codigos_otp DROP CONSTRAINT IF EXISTS codigos_otp_proposito_check;
ALTER TABLE codigos_otp ADD CONSTRAINT codigos_otp_proposito_check
    CHECK (proposito IN ('registro', 'recuperar', 'confirmar', 'compra', 'cambio_celular', 'ingreso', 'cambiar_correo'));
