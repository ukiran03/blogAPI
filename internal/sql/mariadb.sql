-- Create a new UTF-8 `snippetbox` database.
CREATE DATABASE blogapi CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Switch to using the `blogapi` database
USE blogapi;


-- 1. Create the Posts table
CREATE TABLE posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO posts (title, content) VALUES
('Understanding SQL Joins', 'Learning about many-to-many relationships...'),
('Morning Coffee Routine', 'The secret to a good start is the bean quality...'),
('Feeling Empty', 'Today I am feeling empty/alone as always...');

-- 2. Create the Tags table
-- 'name' is unique to prevent duplicate tags
CREATE TABLE tags (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

INSERT INTO tags (name) VALUES
('Technology'),
('Life'),
('Status');


-- 3. Create the Join Table (Post_Tags)
-- Using a three-table (Many-To-Many) pattern
CREATE TABLE post_tags (
    post_id INT NOT NULL,
    tag_id INT NOT NULL,
    PRIMARY KEY (post_id, tag_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

INSERT INTO post_tags (post_id, tag_id) VALUES
-- Links for Post 1
(1, 1),
(1, 3),
-- Links for Post 2
(2, 2),
-- Links for Post 3
(3, 2),
(3, 3);


-- Verify
-- Show table
SELECT
    p.id,
    p.title,
    GROUP_CONCAT(t.name SEPARATOR ', ') AS tags
FROM posts p
LEFT JOIN post_tags pt ON p.id = pt.post_id
LEFT JOIN tags t ON pt.tag_id = t.id
GROUP BY p.id;

-- Get a single article
SELECT
    p.id,
    p.title,
    p.content,
    p.created_at
    GROUP_CONCAT(t.name SEPARATOR ', ') AS tags
FROM posts p
LEFT JOIN post_tags pt ON p.id = pt.post_id
LEFT JOIN tags t ON pt.tag_id = t.id
WHERE p.id = 1
GROUP BY p.id;

-- Get latest 10 articles
SELECT
  p.id,
  p.title,
  p.content,
  p.created_at,
  GROUP_CONCAT(t.name SEPARATOR ', ') AS tags
FROM posts p
LEFT JOIN post_tags pt ON p.id = pt.post_id
LEFT JOIN tags t ON pt.tag_id = t.id  -- Fixed: pt.tag_id instead of p.tag_id
GROUP BY p.id
ORDER BY p.created_at DESC             -- Better: order by actual time
LIMIT 10;

-- Creating a new user, project agnostic --
CREATE USER 'web'@'localhost';
ALTER USER 'web'@'localhost' IDENTIFIED BY 'web';
-- Privileges for this database --
GRANT SELECT, INSERT, UPDATE, DELETE ON blogapi.* TO 'web'@'localhost';


-- How to delete a post
SELECT id, title FROM posts;
select id, title from posts where title = 'Checking Session Management';
-- 6 to 13
delete from posts where id in (6, 7, 8, 9, 10, 11, 12, 13);
-- Resume from here.
