DROP TABLE IF EXISTS weapon;
CREATE TABLE weapon (
    id      INT AUTO_INCREMENT NOT NULL,
    price   DECIMAL(8,2) NOT NULL,
    gun     VARCHAR(255) NOT NULL,
    skin    VARCHAR(255) NOT NULL, 
    statTrak BIT NOT NULL,
    wear    VARCHAR(255) NOT NULL,
    rarity VARCHAR(255) NOT NULL,
    collection_name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
);