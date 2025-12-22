To implement a many-to-many relationship in a relational database like
MySQL or PostgreSQL, you'll need to define three distinct tables. This
ensures your data remains clean and searchable.

Here is a standard schema using SQL:

### 1. The Schema Definition

```sql
-- 1. Create the Posts table
CREATE TABLE posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 2. Create the Tags table
-- 'name' is unique to prevent duplicate tags
CREATE TABLE tags (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

-- 3. Create the Join Table (Post_Tags)
CREATE TABLE post_tags (
    post_id INT NOT NULL,
    tag_id INT NOT NULL,
    PRIMARY KEY (post_id, tag_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

```

---

### 2. Why this structure?

* **`ON DELETE CASCADE`**: This is crucial. If you delete a blog post,
  the database will automatically remove the links in `post_tags` for
  you, preventing "orphan" data.
* **Composite Primary Key**: In the `post_tags` table, the primary key
  is `(post_id, tag_id)`. This ensures that you can't accidentally tag
  the same post with the same tag twice.
* **Indexing**: Foreign keys are indexed by default in most engines,
  making joins very fast even with millions of rows.

---

### 3. Common Queries

Once your tables are set up, here is how you interact with them:

**To fetch all tags for a specific post:**

```sql
SELECT t.name
FROM tags t
JOIN post_tags pt ON t.id = pt.tag_id
WHERE pt.post_id = 1;

```

**To find all posts that have a specific tag (e.g., 'JavaScript'):**

```sql
SELECT p.title
FROM posts p
JOIN post_tags pt ON p.id = pt.post_id
JOIN tags t ON pt.tag_id = t.id
WHERE t.name = 'JavaScript';

```

**To count how many times each tag is used:**

```sql
SELECT t.name, COUNT(pt.post_id) as usage_count
FROM tags t
LEFT JOIN post_tags pt ON t.id = pt.tag_id
GROUP BY t.name
ORDER BY usage_count DESC;

```

Would you like me to show you how to write the **INSERT** logic (how
to handle creating a post and its tags at the same time) in a specific
language like Node.js or Python?
