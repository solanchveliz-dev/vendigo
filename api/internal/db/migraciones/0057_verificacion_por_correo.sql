-- Verificación por correo (sin SMS): el código de 6 dígitos puede llegar al correo.
-- celular_verificado sigue significando "el celular se comprobó por SMS"; email_verificado, que el
-- correo se comprobó (con el código o porque lo garantiza Google). Una cuenta está confirmada con
-- cualquiera de los dos. Solo un celular verificado por SMS permite unir pedidos antiguos por celular.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS email_verificado BOOLEAN NOT NULL DEFAULT false;
UPDATE usuarios SET email_verificado = true WHERE google_sub IS NOT NULL;

-- Correo de quien compra sin cuenta: para enviarle el código y el enlace de seguimiento.
ALTER TABLE pedidos ADD COLUMN IF NOT EXISTS comprador_email TEXT;
