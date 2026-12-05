use laravel::prelude::*;

use crate::http::handlers::{benchmark, customers, health};

pub fn routes(route: &mut Router) {
    route.get("/health", health::show);

    route.get("/customers/search", customers::search);
    route.get("/customers", customers::index);
    route.post("/customers", customers::store);
    route.get("/customers/{customer}", customers::show);
    route.put("/customers/{customer}", customers::update);
    route.delete("/customers/{customer}", customers::destroy);

    route.get("/benchmark/cpu", benchmark::cpu);
    route.get("/benchmark/json", benchmark::json_payload);
    route.get("/benchmark/cache", benchmark::cache_bench);

    route.fallback(async || laravel::abort(404));
}
