SELECT 'CREATE DATABASE authula'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'authula')\gexec
