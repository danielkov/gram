-- atlas:txmode none

-- Modify "mcp_servers" table
ALTER TABLE "mcp_servers" ADD CONSTRAINT "mcp_servers_private_remote_requires_issuer_check" CHECK ((remote_mcp_server_id IS NULL) OR (visibility <> 'private'::text) OR (user_session_issuer_id IS NOT NULL)), ADD CONSTRAINT "mcp_servers_tunneled_requires_issuer_check" CHECK ((tunneled_mcp_server_id IS NULL) OR (user_session_issuer_id IS NOT NULL));
-- Drop index "user_session_issuers_project_default_key" from table: "user_session_issuers"
DROP INDEX CONCURRENTLY "user_session_issuers_project_default_key";
-- Modify "user_session_issuers" table
ALTER TABLE "user_session_issuers" DROP CONSTRAINT "user_session_issuers_classification_check", DROP COLUMN "classification";
