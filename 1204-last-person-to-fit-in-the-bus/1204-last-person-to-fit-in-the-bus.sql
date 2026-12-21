# Write your MySQL query statement below
SELECT person_name
FROM (SELECT *, SUM(weight) OVER (ORDER BY turn) as total FROM Queue) q
WHERE total <= 1000
ORDER BY total DESC
LIMIT 1;