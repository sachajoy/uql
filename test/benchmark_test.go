package test

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/parser"
	"uql/internal/schema_manager"
	"uql/internal/types"

	"go.mongodb.org/mongo-driver/bson"
)

type FinalMetrics struct {
   InsertTime    time.Duration
   SelectTime    time.Duration 
   InsertMemory  uint64  // Add these
    SelectMemory  uint64  // Add these
   SuccessRate   float64
}

func init() {
   os.Setenv("POSTGRES_URI", "postgresql://user:password@postgres:5432/your_database")
   os.Setenv("MONGODB_URI", "mongodb://root:rootpassword@mongodb:27017")
   database.ConnectPostgres()
   database.ConnectMongoDB()
}

func BenchmarkDatabases(b *testing.B) {
   ctx := context.Background()
   manager, _ := schema_manager.NewManager()
   metrics := make(map[string]*FinalMetrics)
   
   recordCount := 5000

   tests := []struct {
       name     string
       insert   func(i int) error
       select_  func() error
   }{
       {
           name: "UQL_Postgres",
           insert: func(i int) error {
               query := fmt.Sprintf(`INSERT INTO benchmark_table @postgres (id, name, value) VALUES ('%d', 'name-%d', %d)`, i, i, i)
               parsedQuery, _ := parser.ParseUQL(query)
               validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
               return executor.ExecuteQuery(validatedQuery)
           },
           select_: func() error {
               query := `SELECT * FROM benchmark_table @postgres WHERE value > 2500`
               parsedQuery, _ := parser.ParseUQL(query)
               validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
               return executor.ExecuteQuery(validatedQuery)
           },
       },
       {
           name: "Native_Postgres", 
           insert: func(i int) error {
               _, err := database.PostgresDB.Exec(ctx,
                   "INSERT INTO benchmark_table (id, name, value) VALUES ($1, $2, $3)",
                   fmt.Sprintf("%d", i), fmt.Sprintf("name-%d", i), i)
               return err
           },
           select_: func() error {
               rows, err := database.PostgresDB.Query(ctx, "SELECT * FROM benchmark_table WHERE value > $1", 2500)
               if err == nil {
                   defer rows.Close()
               }
               return err
           },
       },
       {
           name: "UQL_MongoDB",
           insert: func(i int) error {
               query := fmt.Sprintf(`INSERT INTO benchmark_table @mongo (id, name, value) VALUES ('%d', 'name-%d', %d)`, i, i, i)
               parsedQuery, _ := parser.ParseUQL(query)
               parsedQuery.Conditions = map[string]string{"database": types.DBTypeMongoDB}
               validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
               return executor.ExecuteQuery(validatedQuery)
           },
           select_: func() error {
               query := `SELECT * FROM benchmark_table @mongo WHERE value > 2500`
               parsedQuery, _ := parser.ParseUQL(query)
               parsedQuery.Conditions = map[string]string{"database": types.DBTypeMongoDB}
               validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
               return executor.ExecuteQuery(validatedQuery)
           },
       },
       {
           name: "Native_MongoDB",
           insert: func(i int) error {
               _, err := database.MongoDB.Database("your_database").Collection("benchmark_table").InsertOne(ctx, bson.D{
                   {"id", fmt.Sprintf("%d", i)},
                   {"name", fmt.Sprintf("name-%d", i)},
                   {"value", i},
               })
               return err
           },
           select_: func() error {
               cursor, err := database.MongoDB.Database("your_database").Collection("benchmark_table").Find(ctx,
                   bson.D{{"value", bson.D{{"$gt", 2500}}}})
               if err == nil {
                   defer cursor.Close(ctx)
               }
               return err
           },
       },
   }

   for _, tt := range tests {
	metrics[tt.name] = &FinalMetrics{}
	setupSchemas(b, ctx, manager)
	
	var m runtime.MemStats
	successCount := 0

	// Insert benchmark
	runtime.ReadMemStats(&m)
	startMem := m.Alloc
	start := time.Now()

	for i := 0; i < recordCount; i++ {
		if err := tt.insert(i); err == nil {
			successCount++
		}
	}
	metrics[tt.name].InsertTime = time.Since(start)
	
	runtime.ReadMemStats(&m)
	metrics[tt.name].InsertMemory = m.Alloc - startMem

	// Select benchmark
	runtime.ReadMemStats(&m)
	startMem = m.Alloc
	start = time.Now()

	if err := tt.select_(); err == nil {
		successCount++
	}
	metrics[tt.name].SelectTime = time.Since(start)
	
	runtime.ReadMemStats(&m)
	metrics[tt.name].SelectMemory = m.Alloc - startMem
	
	metrics[tt.name].SuccessRate = float64(successCount) / float64(recordCount+1) * 100
	cleanupSchemas(ctx)
}

printResults(metrics, recordCount)
}

func setupSchemas(b *testing.B, ctx context.Context, manager *schema_manager.Manager) {
   database.PostgresDB.Exec(ctx, "DROP TABLE IF EXISTS benchmark_table")
   _, err := database.PostgresDB.Exec(ctx, `
       CREATE TABLE benchmark_table (
           id TEXT PRIMARY KEY,
           name TEXT,
           value INTEGER
       )`)
   if err != nil {
       b.Fatal(err)
   }

   database.MongoDB.Database("your_database").Collection("benchmark_table").Drop(ctx)
   err = database.MongoDB.Database("your_database").CreateCollection(ctx, "benchmark_table")
   if err != nil {
       b.Fatal(err)
   }
}

func cleanupSchemas(ctx context.Context) {
   database.PostgresDB.Exec(ctx, "DROP TABLE IF EXISTS benchmark_table")
   database.MongoDB.Database("your_database").Collection("benchmark_table").Drop(ctx)
}

func printResults(metrics map[string]*FinalMetrics, recordCount int) {
	fmt.Printf("\n=== BENCHMARK RESULTS (%d records) ===\n", recordCount)
	fmt.Printf("%-15s %-12s %-12s %-12s %-12s %-10s\n", 
		"Database", "Insert", "Select", "InsertMem", "SelectMem", "Success")
	fmt.Println(strings.Repeat("-", 75))
 
	for name, m := range metrics {
		fmt.Printf("%-15s %-12s %-12s %-12.2f %-12.2f %-10.1f%%\n",
			name,
			m.InsertTime.Round(time.Millisecond),
			m.SelectTime.Round(time.Millisecond),
			float64(m.InsertMemory)/1024/1024,
			float64(m.SelectMemory)/1024/1024,
			m.SuccessRate)
	}
}

func validatePostgresInsert(ctx context.Context, i int) bool {
   var count int
   err := database.PostgresDB.QueryRow(ctx,
       "SELECT COUNT(*) FROM benchmark_table WHERE id = $1 AND name = $2 AND value = $3",
       fmt.Sprintf("%d", i), fmt.Sprintf("name-%d", i), i).Scan(&count)
   return err == nil && count == 1
}

func validatePostgresSelect(ctx context.Context, threshold int) bool {
   var count int 
   err := database.PostgresDB.QueryRow(ctx,
       "SELECT COUNT(*) FROM benchmark_table WHERE value > $1", threshold).Scan(&count)
   return err == nil && count > 0
}

func validateMongoInsert(ctx context.Context, i int) bool {
   count, err := database.MongoDB.Database("your_database").Collection("benchmark_table").CountDocuments(ctx,
       bson.D{
           {"id", fmt.Sprintf("%d", i)},
           {"name", fmt.Sprintf("name-%d", i)},
           {"value", i},
       })
   return err == nil && count == 1
}

func validateMongoSelect(ctx context.Context, threshold int) bool {
   count, err := database.MongoDB.Database("your_database").Collection("benchmark_table").CountDocuments(ctx,
       bson.D{{"value", bson.D{{"$gt", threshold}}}})
   return err == nil && count > 0
}

// package test

// import (
// 	"context"
// 	"encoding/csv"
// 	"fmt"
// 	"os"
// 	"runtime"
// 	"strings"
// 	"testing"
// 	"time"
// 	"uql/internal/database"
// 	"uql/internal/executor"
// 	"uql/internal/parser"
// 	"uql/internal/schema_manager"

// 	"go.mongodb.org/mongo-driver/bson"
// )

// const (
//     INSERT_COUNT = 100
//     SELECT_COUNT = 50
// )

// type BenchmarkResult struct {
//     Database    string
//     Operation   string
//     AvgLatency  float64
//     SuccessRate float64
//     MemoryUsed  float64
//     CPUUsage    float64
// }

// var benchmarkResults []BenchmarkResult

// // BenchmarkUQLPostgres tests UQL performance with PostgreSQL
// func BenchmarkUQLPostgres(b *testing.B) {
//     setupTestB()
//     manager, _ := schema_manager.NewManager()

//     b.Run("UQLPostgres_CreateTable", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
            
//             query := `CREATE TABLE benchmark_table @postgres (
//                 id TEXT PRIMARY KEY,
//                 name TEXT,
//                 value INTEGER
//             ) WITH (schema = "public")`
            
//             parsedQuery, _ := parser.ParseUQL(query)
//             validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//             if err := executor.ExecuteQuery(validatedQuery); err == nil {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL Postgres",
//             Operation:   "Create Table",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("UQLPostgres_BulkInsert", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < INSERT_COUNT; j++ {
//                 query := fmt.Sprintf(`INSERT INTO benchmark_table @postgres (id, name, value) 
//                     VALUES ('id_%d', 'name_%d', %d)`, j, j, j)
                
//                 parsedQuery, _ := parser.ParseUQL(query)
//                 validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//                 if err := executor.ExecuteQuery(validatedQuery); err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL Postgres",
//             Operation:   "Bulk Insert",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("UQLPostgres_Select", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < SELECT_COUNT; j++ {
//                 query := fmt.Sprintf(`SELECT * FROM benchmark_table @postgres WHERE value > %d`, j)
//                 parsedQuery, _ := parser.ParseUQL(query)
//                 validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//                 if err := executor.ExecuteQuery(validatedQuery); err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL Postgres",
//             Operation:   "Select",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })
// }

// // BenchmarkUQLMongo tests UQL performance with MongoDB
// func BenchmarkUQLMongo(b *testing.B) {
//     setupTestB()
//     manager, _ := schema_manager.NewManager()

//     b.Run("UQLMongo_CreateCollection", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
            
//             query := `CREATE TABLE benchmark_table @mongo (
//                 id STRING indexBy,
//                 name STRING,
//                 value INTEGER
//             ) WITH (database = "your_database")`
            
//             parsedQuery, _ := parser.ParseUQL(query)
//             validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//             if err := executor.ExecuteQuery(validatedQuery); err == nil {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL MongoDB",
//             Operation:   "Create Collection",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("UQLMongo_BulkInsert", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < INSERT_COUNT; j++ {
//                 query := fmt.Sprintf(`INSERT INTO benchmark_table @mongo (id, name, value) 
//                     VALUES ('id_%d', 'name_%d', %d)`, j, j, j)
                
//                 parsedQuery, _ := parser.ParseUQL(query)
//                 validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//                 if err := executor.ExecuteQuery(validatedQuery); err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL MongoDB",
//             Operation:   "Bulk Insert",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("UQLMongo_Select", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < SELECT_COUNT; j++ {
//                 query := fmt.Sprintf(`SELECT * FROM benchmark_table @mongo WHERE value > %d`, j)
//                 parsedQuery, _ := parser.ParseUQL(query)
//                 validatedQuery, _ := manager.ValidateAndUpdateSchema(parsedQuery)
//                 if err := executor.ExecuteQuery(validatedQuery); err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "UQL MongoDB",
//             Operation:   "Select",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })
// }

// // BenchmarkPostgres tests native PostgreSQL performance
// func BenchmarkPostgres(b *testing.B) {
//     setupTestB()
//     ctx := context.Background()

//     b.Run("Postgres_CreateTable", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
            
//             _, err := database.PostgresDB.Exec(ctx, `
//                 CREATE TABLE IF NOT EXISTS benchmark_table (
//                     id TEXT PRIMARY KEY,
//                     name TEXT,
//                     value INTEGER
//                 )
//             `)
            
//             if err == nil {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native Postgres",
//             Operation:   "Create Table",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("Postgres_BulkInsert", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < INSERT_COUNT; j++ {
//                 _, err := database.PostgresDB.Exec(ctx,
//                     "INSERT INTO benchmark_table (id, name, value) VALUES ($1, $2, $3)",
//                     fmt.Sprintf("id_%d", j),
//                     fmt.Sprintf("name_%d", j),
//                     j,
//                 )
//                 if err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native Postgres",
//             Operation:   "Bulk Insert",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("Postgres_Select", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < SELECT_COUNT; j++ {
//                 rows, err := database.PostgresDB.Query(ctx,
//                     "SELECT * FROM benchmark_table WHERE value > $1",
//                     j,
//                 )
//                 if err != nil {
//                     success = false
//                     break
//                 }
//                 rows.Close()
// 			}
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native Postgres",
//             Operation:   "Select",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })
// }

// // BenchmarkMongoDB tests native MongoDB performance
// func BenchmarkMongoDB(b *testing.B) {
//     setupTestB()
//     ctx := context.Background()
//     coll := database.MongoDB.Database("your_database").Collection("benchmark_table")

//     b.Run("MongoDB_CreateCollection", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             err := database.MongoDB.Database("your_database").CreateCollection(ctx, "benchmark_table")
//             if err == nil {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native MongoDB",
//             Operation:   "Create Collection",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("MongoDB_BulkInsert", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < INSERT_COUNT; j++ {
//                 doc := bson.D{
//                     {"id", fmt.Sprintf("id_%d", j)},
//                     {"name", fmt.Sprintf("name_%d", j)},
//                     {"value", j},
//                 }
//                 _, err := coll.InsertOne(ctx, doc)
//                 if err != nil {
//                     success = false
//                     break
//                 }
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native MongoDB",
//             Operation:   "Bulk Insert",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })

//     b.Run("MongoDB_Select", func(b *testing.B) {
//         var successCount int
//         var m runtime.MemStats
//         var totalTime time.Duration
        
//         runtime.ReadMemStats(&m)
//         startMem := m.Alloc
//         startCPU := getCPUUsage()

//         for i := 0; i < b.N; i++ {
//             start := time.Now()
//             success := true
            
//             for j := 0; j < SELECT_COUNT; j++ {
//                 filter := bson.D{{"value", bson.D{{"$gt", j}}}}
//                 cursor, err := coll.Find(ctx, filter)
//                 if err != nil {
//                     success = false
//                     break
//                 }
//                 cursor.Close(ctx)
//             }
            
//             if success {
//                 successCount++
//                 totalTime += time.Since(start)
//             }
//         }

//         runtime.ReadMemStats(&m)
//         endMem := m.Alloc
//         endCPU := getCPUUsage()

//         benchmarkResults = append(benchmarkResults, BenchmarkResult{
//             Database:    "Native MongoDB",
//             Operation:   "Select",
//             AvgLatency:  float64(totalTime.Nanoseconds()) / float64(1e6) / float64(b.N),
//             SuccessRate: (float64(successCount) / float64(b.N)) * 100,
//             MemoryUsed:  float64(endMem-startMem) / 1024 / 1024,
//             CPUUsage:    endCPU - startCPU,
//         })
//     })
// }

// func setupTestB() {
//     ctx := context.Background()
//     database.ConnectPostgres()
//     database.ConnectMongoDB()
//     database.PostgresDB.Exec(ctx, "DROP TABLE IF EXISTS benchmark_table")
//     database.MongoDB.Database("your_database").Collection("benchmark_table").Drop(ctx)
// }

// func TestMain(m *testing.M) {
//     code := m.Run()
//     if len(benchmarkResults) > 0 {
//         saveResults()
//     }
//     os.Exit(code)
// }

// func saveResults() {
//     // First print the formatted summary
//     fmt.Println("\n=== BENCHMARK RESULTS SUMMARY ===")
//     fmt.Println("Operation Performance (Lower time per op is better)")
//     fmt.Println(strings.Repeat("-", 80))
//     fmt.Printf("%-15s %-25s %-20s %-15s\n", "Database", "Operation", "Time per Op", "Ops per Sec")
//     fmt.Println(strings.Repeat("-", 80))

//     // Group results by operation type
//     operations := []string{"Create", "Insert", "Select"}
//     databases := []string{"UQL Postgres", "UQL MongoDB", "Native Postgres", "Native MongoDB"}

//     for _, op := range operations {
//         for _, db := range databases {
//             for _, result := range benchmarkResults {
//                 if strings.Contains(result.Operation, op) && strings.HasPrefix(result.Database, db) {
//                     opsPerSec := 1000.0 / result.AvgLatency // Convert ms latency to ops/sec
//                     timePerOp := fmt.Sprintf("%.2f ms", result.AvgLatency)
//                     if result.AvgLatency < 1.0 {
//                         timePerOp = fmt.Sprintf("%.2f µs", result.AvgLatency*1000)
//                     }
//                     fmt.Printf("%-15s %-25s %-20s %-15.1f\n",
//                         result.Database,
//                         result.Operation,
//                         timePerOp,
//                         opsPerSec)
//                 }
//             }
//         }
//         fmt.Println(strings.Repeat("-", 80))
//     }

//     // Save to CSV as before
//     f, _ := os.Create("benchmark_results.csv")
//     defer f.Close()

//     writer := csv.NewWriter(f)
//     defer writer.Flush()

//     // Write header
//     writer.Write([]string{
//         "Database",
//         "Operation",
//         "AvgLatency(ms)",
//         "SuccessRate(%)",
//         "MemoryUsed(MB)",
//         "CPUUsage(%)",
//     })

//     // Write results
//     for _, result := range benchmarkResults {
//         writer.Write([]string{
//             result.Database,
//             result.Operation,
//             fmt.Sprintf("%.2f", result.AvgLatency),
//             fmt.Sprintf("%.2f", result.SuccessRate),
//             fmt.Sprintf("%.2f", result.MemoryUsed),
//             fmt.Sprintf("%.2f", result.CPUUsage),
//         })
//     }

//     fmt.Printf("\nDetailed results saved to benchmark_results.csv\n")
// }

// func getCPUUsage() float64 {
//     var stats runtime.MemStats
//     runtime.ReadMemStats(&stats)
//     return float64(stats.Sys) / float64(1024*1024)
// }