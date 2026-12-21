import {loadR14Migrator} from '../src/r14-managed-config.mjs';
import {verifyMigrator,applyRuntimePolicy} from '../src/r14-database-policy.mjs';
import {createDatabasePool,migrate} from '../src/postgres-store.mjs';
let pool;
try{
 const {database,options}=loadR14Migrator();
 pool=createDatabasePool(options);
 await verifyMigrator(pool,database);
 await migrate(pool);
 await applyRuntimePolicy(pool,database);
 console.log('R14_MIGRATIONS_AND_EXPLICIT_RUNTIME_GRANTS_VERIFIED');
}catch{console.error('R14_PROVISIONING_DENIED');process.exitCode=1}finally{await pool?.end()}
