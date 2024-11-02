# UQL Development Checklist

### Week 1 (Nov 1 - Nov 5): Initial Setup & Basic Component Development

#### Nov 1 (Wednesday) - Initial Setup
- [ ] **Set up GitHub repository structure:**
  - [ ] Create repo structure with separate folders for each service.
  - [ ] Add `README.md` with project overview.
  - [ ] Establish branch protection rules and feature branch naming conventions.
- [ ] **Docker Environment:**
  - [ ] Create `Dockerfile` with Go base images.
  - [ ] Test basic containerization of a sample Go file.
  - [ ] Set up `.dockerignore` to exclude unnecessary files.
- [ ] **CI/CD Setup:**
  - [ ] Use GitHub Actions for CI/CD.
  - [ ] Add basic YAML file to test, build, and push Docker images on PRs.
  - [ ] Verify CI/CD workflow by creating and merging a test PR.
- [ ] **Define Testing Workflow:**
  - [ ] Add a testing folder in each service directory.
  - [ ] Add mock data in JSON format for Parser and Schema Manager.
  - [ ] Write initial tests in testing directory to validate CI/CD integration.

#### Nov 2 (Thursday) - Monolithic Structure Setup
- [ ] **Monolithic Code Structure:**
  - [ ] Set up main directory structure for monolithic application.
  - [ ] Define entry points and module organization.
- [ ] **Define Interfaces for Modules:**
  - [ ] Write service interfaces for Parser, Executor, and Schema Manager.
  - [ ] Create example functions for each module in Go for testing.
- [ ] **Containerization:**
  - [ ] Update Dockerfile to accommodate monolithic dependencies.
  - [ ] Add `docker-compose.yml` to run application locally.
  - [ ] Verify module communication within the monolithic structure by running simple requests in CLI.

#### Nov 3 (Friday) - Parser Development
- [ ] **Develop Basic Parser Functionality:**
  - [ ] Write functions for syntax validation and error handling.
  - [ ] Define data structures in Go for parsed command storage.
- [ ] **Define Initial Tests:**
  - [ ] Write unit tests to validate basic parsing output.
- [ ] **Schema Manager Setup:**
  - [ ] Develop schema retrieval functions for PostgreSQL, MongoDB, and Redis.
  - [ ] Write a mock schema with dummy data for testing.
  - [ ] Write unit tests for basic functions in Parser and Schema Manager.
  - [ ] Confirm tests pass in CI/CD pipeline.

#### Nov 4 (Saturday) - Parser and Schema Manager Development
- [ ] **Advanced Parsing:**
  - [ ] Add parsing for nested commands, JOINs, and aggregations.
  - [ ] Test complex parsing scenarios with mock queries.
- [ ] **Error Handling and Logging:**
  - [ ] Implement error handling with clear response codes.
  - [ ] Add logging functionality for debugging.
- [ ] **Connection Pooling in Schema Manager:**
  - [ ] Set up connection pools for each database.
  - [ ] Test connection persistence and query latency.
- [ ] **Functional Testing:**
  - [ ] Test parsing output for valid and invalid commands.
  - [ ] Verify Schema Manager retrieves correct schema info.

#### Nov 5 (Sunday) - Integration & Testing
- [ ] **Integrate Parser & Schema Manager:**
  - [ ] Connect Parser output to Schema Manager’s schema retrieval.
  - [ ] Test end-to-end parsing and schema validation.
- [ ] **Database Connections:**
  - [ ] Test connectivity to PostgreSQL, MongoDB, and Redis.
  - [ ] Write retry logic for failed database connections.
- [ ] **Integration Testing:**
  - [ ] Write integration tests for Parser and Schema Manager interactions.
  - [ ] Record initial metrics for response time and latency.

---

### Week 2 (Nov 6 - Nov 12): Core Component Development (Executor and Query Engine)

#### Nov 6-8 - Executor Development
- [ ] **Refine Parser Integration:**
  - [ ] Modify Parser to support CRUD command breakdown for Executor.
  - [ ] Test CRUD parsing flow to ensure Executor receives correct input.
- [ ] **Develop Executor CRUD Operations:**
  - [ ] Implement Create, Read, Update, and Delete operations.
  - [ ] Add validation to handle incorrect commands gracefully.
- [ ] **Write Unit Tests:**
  - [ ] Develop unit tests for CRUD functions in Executor.
  - [ ] Validate Executor responses with mock database connections.

#### Nov 9-12 - Query Engine Development
- [ ] **Extend Parser for JOINs & Aggregations:**
  - [ ] Write functions in Parser for handling JOIN and aggregate syntax.
  - [ ] Test Parser output for complex queries.
- [ ] **Query Engine JOIN Logic:**
  - [ ] Implement basic JOIN logic for cross-database queries.
  - [ ] Test JOIN functionality between PostgreSQL and MongoDB.
- [ ] **Integration Testing:**
  - [ ] Test Query Engine with mock queries for JOINs and aggregations.
  - [ ] Confirm accuracy of aggregated data.

---

### Week 3 (Nov 13 - Nov 19): CLI and Command Handling

#### Nov 13-15 - CLI Setup
- [ ] **CLI Command Parsing:**
  - [ ] Write CLI commands for connect, query, and schema.
  - [ ] Integrate CLI with module endpoints.
- [ ] **Executor Command Linking:**
  - [ ] Link CLI commands to Executor CRUD functions.
  - [ ] Test CRUD commands via CLI.
- [ ] **CLI Usability Testing:**
  - [ ] Gather feedback from team on CLI functionality.
  - [ ] Refine CLI error handling and output formatting.

#### Nov 16-19 - Advanced CLI & Query Engine Features
- [ ] **Expand CLI Commands:**
  - [ ] Implement show schema and describe table commands.
  - [ ] Connect CLI schema commands with Schema Manager.
- [ ] **Cross-Database JOINs:**
  - [ ] Finalize Query Engine’s support for complex JOINs.
  - [ ] Test multi-database JOIN queries for performance.
- [ ] **Testing CLI and Query Engine:**
  - [ ] Conduct functional and performance testing for CLI queries.
  - [ ] Validate query output against direct database results.

---

### Week 4 (Nov 20 - Nov 26): Advanced Feature Development & Testing

#### Nov 20-22 - Query Engine & Schema Handling
- [ ] **Dynamic Schema Handling:**
  - [ ] Enable Schema Manager to adapt schemas based on queries.
  - [ ] Test schema retrieval for different databases.
- [ ] **Optimize Query Engine:**
  - [ ] Add optimization for JOINs and aggregations.
  - [ ] Run load tests for performance tuning.
- [ ] **Stress Testing:**
  - [ ] Simulate high load scenarios with concurrent users.
  - [ ] Record latency and resource usage metrics.

---

### Week 5 (Nov 27 - Dec 3): Final Testing & Compatibility

#### Nov 27-30 - Compatibility & Usability Testing
- [ ] **Compatibility Tests:**
  - [ ] Check UQL’s compatibility with different database versions.
  - [ ] Test UQL across OS environments.
- [ ] **Final Optimization:**
  - [ ] Ensure efficient memory and CPU usage in Query Engine.
  - [ ] Document optimization methods.
- [ ] **Final Usability Testing:**
  - [ ] Conduct final usability testing and collect feedback.
  - [ ] Implement minor improvements based on user input.

#### Dec 1-3 - Wrap-up & Documentation
- [ ] **Code Review:** Cross-review code and check documentation for each component.
- [ ] **Final Presentation:** Prepare slides covering architecture, development, and testing.
- [ ] **Submit Project:** Finalize submission documentation, and submit.
