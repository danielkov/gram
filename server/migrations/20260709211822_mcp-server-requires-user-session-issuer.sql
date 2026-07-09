-- atlas:txmode none

-- Add the issuer-required constraints NOT VALID (brief lock, no full table
-- scan), then VALIDATE in a separate transaction (SHARE UPDATE EXCLUSIVE, does
-- not block reads/writes). Existing rows must already satisfy the constraints
-- or VALIDATE fails, so clean any violating rows before deploying.
ALTER TABLE "mcp_servers" ADD CONSTRAINT "mcp_servers_private_remote_requires_issuer_check" CHECK ((remote_mcp_server_id IS NULL) OR (visibility <> 'private'::text) OR (user_session_issuer_id IS NOT NULL)) NOT VALID;
ALTER TABLE "mcp_servers" ADD CONSTRAINT "mcp_servers_tunneled_requires_issuer_check" CHECK ((tunneled_mcp_server_id IS NULL) OR (user_session_issuer_id IS NOT NULL)) NOT VALID;
ALTER TABLE "mcp_servers" VALIDATE CONSTRAINT "mcp_servers_private_remote_requires_issuer_check";
ALTER TABLE "mcp_servers" VALIDATE CONSTRAINT "mcp_servers_tunneled_requires_issuer_check";
