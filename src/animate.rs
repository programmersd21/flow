const STIFFNESS: f64 = 75.0;
const DAMPING: f64 = 14.0;

pub fn spring(current: f64, target: f64, velocity: &mut f64, dt: f64) -> f64 {
    let target = if target.is_finite() { target } else { 0.0 };
    let current = if current.is_finite() { current } else { target };
    if !velocity.is_finite() {
        *velocity = 0.0;
    }
    if dt <= 0.0 || !dt.is_finite() {
        return current;
    }

    let force = STIFFNESS * (target - current);
    *velocity += force * dt;
    *velocity *= (-DAMPING * dt).exp();
    if velocity.abs() < 0.0001 {
        *velocity = 0.0;
    }
    let res = current + *velocity * dt;
    if res.is_finite() { res } else { target }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn spring_converges_toward_target() {
        let mut val = 0.0;
        let mut vel = 0.0;
        for _ in 0..60 {
            val = spring(val, 100.0, &mut vel, 1.0 / 30.0);
        }
        assert!((val - 100.0).abs() < 1.0);
    }
}
