-- VendiGo cobra sus planes, ventas extra, impulsos y créditos de IA solo con Mercado Pago (su propia cuenta).
-- Culqi se retiró del proyecto. Esta migración no borra datos: solo ordena nombres y cobros pendientes.

-- 1. Los cobros pendientes que se habían creado para Culqi pasan a pagarse con Mercado Pago.
UPDATE pagos_plan SET metodo = 'mercadopago'
WHERE estado = 'pendiente' AND metodo = 'culqi';

-- 2. La columna del cargo del proveedor en pedidos queda con un nombre neutro (no se usaba).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'pedidos' AND column_name = 'culqi_cargo_id') THEN
        ALTER TABLE pedidos RENAME COLUMN culqi_cargo_id TO cargo_proveedor_id;
    END IF;
END $$;
