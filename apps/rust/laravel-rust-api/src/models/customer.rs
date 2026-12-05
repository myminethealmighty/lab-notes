use laravel::model::{Faker, IntoCreate, create, factory, model};
use laravel::time::Timestamp;

#[model]
pub struct Customer {
    pub id: u64,
    pub name: String,
    pub email: String,
    pub phone: Option<String>,
    pub company: Option<String>,
    pub city: Option<String>,
    pub country: Option<String>,
    #[default]
    pub status: String,
    pub notes: Option<String>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

#[factory(Customer)]
pub struct CustomerFactory;

impl CustomerFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Customer> {
        let status = if fake.boolean(20) {
            "inactive"
        } else {
            "active"
        };

        create!(Customer {
            name: fake.name(),
            email: fake.unique().email(),
            phone: Some(fake.phone_number()),
            company: Some(fake.company()),
            city: Some(fake.city()),
            country: Some(fake.country()),
            status: status,
            notes: Some(fake.sentence()),
        })
    }
}
