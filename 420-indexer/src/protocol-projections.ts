import { reconcileBetRandomness420 } from './bet-randomness-provenance.js';
import type { DecodedProtocolEvent420 } from './protocol-decoder.js';
import type { Hex, IndexerLog } from './chain-source.js';
import type { SqlExecutor420, TransactionalSql420 } from './core-projections.js';
import { ProtocolDecoderRegistry420 } from './protocol-decoder.js';

export class ProtocolProjection420 {
  constructor(readonly db: TransactionalSql420, readonly decoders: ProtocolDecoderRegistry420, readonly randomness?: {bet: Hex; canonical: Hex}) {}

  async applyLogs(chainId: bigint, logs: readonly IndexerLog[]): Promise<number> {
    return this.db.transaction((tx) => this.applyLogsTx(chainId, logs, tx));
  }

  async applyLogsTx(chainId: bigint, logs: readonly IndexerLog[], tx: SqlExecutor420): Promise<number> {
    let decodedCount = 0;
      for (const log of logs) {
        const decoded = this.decoders.decode(log);
        if (!decoded) continue;
        decodedCount += 1;
        await tx.query(
          `insert into idx_protocol_events(chain_id, block_number, block_hash, tx_hash, tx_index, log_index, contract_address, protocol, event_name, fields)
           values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::jsonb)
           on conflict (chain_id, block_hash, tx_hash, log_index) do update set
             contract_address=excluded.contract_address,
             protocol=excluded.protocol,
             event_name=excluded.event_name,
             fields=excluded.fields`,
          [chainId.toString(), decoded.blockNumber.toString(), decoded.blockHash, decoded.transactionHash, decoded.transactionIndex, decoded.logIndex, decoded.contractAddress, decoded.protocol, decoded.eventName, JSON.stringify(decoded.fields, (_key, value) => typeof value === 'bigint' ? value.toString() : value)]
        );
      }
    if (this.randomness && decodedCount > 0) {
      // Rebuild from transactional canonical history, so rollback and restart
      // cannot retain a stale in-memory request or result binding.
      const result = await tx.query(
        `select block_number,block_hash,tx_hash,tx_index,log_index,contract_address,protocol,event_name,fields
         from idx_protocol_events where chain_id=$1 and protocol in ('420Randomness','420BetRandomness')
         order by block_number,tx_index,log_index`, [chainId.toString()]
      ) as {rows?: Record<string,unknown>[]};
      if (!result.rows) throw Error('Missing canonical provenance history');
      const events: DecodedProtocolEvent420[] = result.rows.map(r=>({
        protocol:String(r.protocol),eventName:String(r.event_name),contractAddress:String(r.contract_address) as Hex,
        blockNumber:BigInt(String(r.block_number)),blockHash:String(r.block_hash) as Hex,
        transactionHash:String(r.tx_hash) as Hex,transactionIndex:Number(r.tx_index),logIndex:Number(r.log_index),
        fields:(typeof r.fields==='string'?JSON.parse(r.fields):r.fields) as DecodedProtocolEvent420['fields']
      }));
      reconcileBetRandomness420(events,this.randomness.bet,this.randomness.canonical);
    }
    return decodedCount;
  }

  async rollbackTo(blockNumber: bigint | null): Promise<void> {
    await this.db.transaction(async (tx: SqlExecutor420) => {
      if (blockNumber === null) await tx.query('delete from idx_protocol_events');
      else await tx.query('delete from idx_protocol_events where block_number > $1', [blockNumber.toString()]);
    });
  }
}
