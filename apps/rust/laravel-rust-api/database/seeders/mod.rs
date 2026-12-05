use std::env;

use laravel::db::seeder;
use laravel::model::create;

use crate::models::{Customer, User};

#[seeder(default, without_events)]
pub async fn database() -> laravel::Result<()> {
    create!(User::factory() {
        name: "Test User",
        email: "test@example.com",
    })
    .await?;

    let count = env::var("SEED_CUSTOMERS")
        .ok()
        .and_then(|v| v.parse::<usize>().ok())
        .filter(|n| *n > 0)
        .unwrap_or(1000);

    for i in 1..=count {
        let status = if i % 5 == 0 { "inactive" } else { "active" };
        create!(Customer::factory() {
            name: format!("Customer {i}"),
            email: format!("customer{i}@example.test"),
            status: status,
        })
        .await?;
    }

    Ok(())
}
