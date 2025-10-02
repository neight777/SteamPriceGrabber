DROP TABLE IF EXISTS consumer;
CREATE TABLE consumer (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);

DROP TABLE IF EXISTS industrial;
CREATE TABLE industrial (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);

DROP TABLE IF EXISTS milspec;
CREATE TABLE milspec (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);

DROP TABLE IF EXISTS restricted;
CREATE TABLE restricted (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);

DROP TABLE IF EXISTS classified;
CREATE TABLE classified (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);

DROP TABLE IF EXISTS covert;
CREATE TABLE covert (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(100) NOT NULL,
    skin    VARCHAR(100) NOT NULL,
    statTrak BIT NOT NULL,
    wear    VARCHAR(50) NOT NULL,
    collection_name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_skin (gun, skin, statTrak, wear, collection_name)
);