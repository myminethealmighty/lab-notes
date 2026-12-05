use laravel::db;
use laravel::prelude::*;
use serde_json::json;

pub async fn show() -> Json<serde_json::Value> {
    let database = match db::query!("SELECT 1").scalar::<i64>().await {
        Ok(_) => "ok".to_string(),
        Err(err) => format!("error: {err}"),
    };

    let status = if database == "ok" { "ok" } else { "degraded" };

    Json(json!({
        "status": status,
        "runtime": "rust",
        "database": database,
    }))
}
