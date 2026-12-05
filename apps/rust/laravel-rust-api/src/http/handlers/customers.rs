use laravel::db;
use laravel::model::{create, update};
use laravel::pagination::Paginator;
use laravel::prelude::*;
use laravel::validation::Valid;
use serde::Serialize;

use crate::models::Customer;

#[laravel::query]
#[derive(Serialize)]
pub struct IndexQuery {
    per_page: Option<u64>,
}

#[laravel::query]
#[derive(Serialize)]
pub struct SearchQuery {
    #[validate(required, max_length(255))]
    q: String,
    per_page: Option<u64>,
}

#[laravel::input(fills = Customer)]
#[validate(anyone)]
pub struct StoreCustomer {
    #[validate(required, max_length(255))]
    pub name: String,
    #[validate(required, email, max_length(255), unique(Customer::email))]
    pub email: String,
    #[validate(max_length(50))]
    pub phone: Option<String>,
    #[validate(max_length(255))]
    pub company: Option<String>,
    #[validate(max_length(100))]
    pub city: Option<String>,
    #[validate(max_length(100))]
    pub country: Option<String>,
    #[validate(required, one_of("active", "inactive"))]
    pub status: String,
    #[validate(max_length(5000))]
    pub notes: Option<String>,
}

#[laravel::input(fills = Customer)]
#[validate(anyone)]
pub struct UpdateCustomer {
    #[validate(required, max_length(255))]
    pub name: String,
    #[validate(required, email, max_length(255), unique(Customer::email, ignore = route("customer")))]
    pub email: String,
    #[validate(max_length(50))]
    pub phone: Option<String>,
    #[validate(max_length(255))]
    pub company: Option<String>,
    #[validate(max_length(100))]
    pub city: Option<String>,
    #[validate(max_length(100))]
    pub country: Option<String>,
    #[validate(required, one_of("active", "inactive"))]
    pub status: String,
    #[validate(max_length(5000))]
    pub notes: Option<String>,
}

fn per_page(value: Option<u64>) -> u64 {
    value.unwrap_or(15).clamp(1, 100)
}

pub async fn index(Query(query): Query<IndexQuery>) -> laravel::Result<Json<Paginator<Customer>>> {
    let customers = Customer::query()
        .order_by(Customer::id)
        .paginate(per_page(query.per_page))
        .await?
        .appends(&query);

    Ok(Json(customers))
}

pub async fn search(Query(query): Query<SearchQuery>) -> laravel::Result<Json<Paginator<Customer>>> {
    let term = query.q.as_str();
    let customers = Customer::query()
        .filter(db::any([
            Customer::name.contains(term),
            Customer::email.contains(term),
            Customer::company.contains(term),
            Customer::city.contains(term),
        ]))
        .order_by(Customer::id)
        .paginate(per_page(query.per_page))
        .await?
        .appends(&query);

    Ok(Json(customers))
}

pub async fn show(customer: Customer) -> Json<Customer> {
    Json(customer)
}

pub async fn store(Valid(input): Valid<StoreCustomer>) -> laravel::Result<(StatusCode, Json<Customer>)> {
    let customer = create!(Customer { ..input }).await?;
    Ok((StatusCode::CREATED, Json(customer)))
}

pub async fn update(
    mut customer: Customer,
    Valid(input): Valid<UpdateCustomer>,
) -> laravel::Result<Json<Customer>> {
    update!(customer { ..input }).await?;
    Ok(Json(customer))
}

pub async fn destroy(customer: Customer) -> laravel::Result<Json<serde_json::Value>> {
    customer.delete().await?;
    Ok(Json(serde_json::json!({ "deleted": true })))
}
