use laravel::config::database::{ConnectionConfig, Database};
use laravel::config::{self, Env};
use laravel::db::sqlx::mysql::MySqlConnectOptions;

#[config::section]
fn database(env: &Env) -> Database {
    let mut database = Database::from_env(env);

    let mysql = ConnectionConfig::mysql(
        MySqlConnectOptions::new()
            .socket("/tmp/mysql.sock")
            .username("root")
            .database("banca_perf_rust"),
    );

    database.add_connection("mysql", mysql).apply_env(env);

    database
}
