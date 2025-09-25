DROP TABLE IF EXISTS consumer;
CREATE TABLE consumer (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

DROP TABLE IF EXISTS industrial;
CREATE TABLE industrial (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

DROP TABLE IF EXISTS milspec;
CREATE TABLE milspec (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

DROP TABLE IF EXISTS restricted;
CREATE TABLE restricted (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

DROP TABLE IF EXISTS classified;
CREATE TABLE classified (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

DROP TABLE IF EXISTS covert;
CREATE TABLE covert (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);

