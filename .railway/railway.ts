import { defineRailway, github, project, service } from "railway/iac";

export const partial = "api";
export default defineRailway(() => {
  const api = service("api", {
    source: github("urlspace/api", { branch: "main" }),
    build: { builder: "DOCKERFILE", dockerfilePath: "Dockerfile" },
    healthcheck: "/v1/status",
    preDeploy: "sh -c 'migrate -path ./sql/migrations -database $DATABASE_URL up'",
    replicas: { "europe-west4-drams3a": 1 },
    domains: [{ domain: "api.url.space", port: 3000 }],
  });

  return project("url.space-api", {
    variables: { managed: false },
    resources: [api],
  });
});
