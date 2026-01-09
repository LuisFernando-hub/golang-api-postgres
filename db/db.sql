create table product (
    id serial primary key,
    product_name varchar(50) not null,
    price numeric(10,2) not null
);