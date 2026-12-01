-- Seguridad de la cuenta con avisos por correo.
--
-- 1. "No fui yo": cada aviso de seguridad que llega al correo trae un enlace de un solo uso. Al tocarlo se
--    cierran todas las sesiones y la cuenta queda bloqueada hasta que la dueña cree una contraseña nueva
--    con "¿Olvidaste tu contraseña?". Si el aviso era por un cambio de correo, además se devuelve el correo
--    anterior (restaurar_email), para que el código de recuperación le llegue a ella y no a quien lo cambió.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS bloqueada_por_seguridad BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS enlaces_no_fui_yo (
    token_hash      TEXT PRIMARY KEY,                -- solo el hash: el enlace en sí no se guarda
    usuario_id      UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    restaurar_email TEXT,
    usado           BOOLEAN NOT NULL DEFAULT false,
    creado_en       TIMESTAMPTZ NOT NULL DEFAULT now(),
    expira_en       TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS enlaces_no_fui_yo_usuario ON enlaces_no_fui_yo (usuario_id);

-- 2. Cambiar el correo: el nuevo queda pendiente hasta confirmar el código que se le envía.
CREATE TABLE IF NOT EXISTS cambios_correo (
    usuario_id   UUID PRIMARY KEY REFERENCES usuarios(id) ON DELETE CASCADE,
    correo_nuevo TEXT NOT NULL,
    expira_en    TIMESTAMPTZ NOT NULL
);

-- 3. Verificación en dos pasos con un código al correo (además de la app y del SMS).
ALTER TABLE usuarios DROP CONSTRAINT IF EXISTS usuarios_mfa_metodo_check;
ALTER TABLE usuarios ADD CONSTRAINT usuarios_mfa_metodo_check CHECK (mfa_metodo IN ('app', 'sms', 'correo'));
