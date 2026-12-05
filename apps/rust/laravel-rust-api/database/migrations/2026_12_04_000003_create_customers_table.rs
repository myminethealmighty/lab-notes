use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("customers", |table| {
            table.id();
            table.string("name");
            table.string("email").unique();
            table.string("phone").length(50).nullable();
            table.string("company").nullable();
            table.string("city").length(100).nullable();
            table.string("country").length(100).nullable();
            table.string("status").length(20).default("active");
            table.text("notes").nullable();
            table.timestamps();

            table.index(["status"]);
            table.index(["name"]);
            table.index(["city", "country"]);
        })
        .await
}
