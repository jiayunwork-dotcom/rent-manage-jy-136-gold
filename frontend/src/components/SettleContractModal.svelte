<script>
  import { postData } from '../api.js'

  export let contract
  export let onClose
  export let onSuccess

  let checkOutDate = ''
  let damageCompensation = 0
  let remarks = ''
  let loading = false
  let calculating = false
  let calculation = null

  $: if (contract) {
    checkOutDate = new Date().toISOString().split('T')[0]
    calculation = null
  }

  async function calculateSettlement() {
    if (!checkOutDate) {
      alert('请选择退房日期')
      return
    }

    calculating = true
    try {
      calculation = await postData('/contracts/calculate-settlement', {
        contract_id: contract.id,
        check_out_date: checkOutDate,
        damage_compensation: parseFloat(damageCompensation) || 0,
        remarks: remarks
      })
    } catch (e) {
      alert('计算失败: ' + e.message)
    } finally {
      calculating = false
    }
  }

  async function handleSubmit() {
    if (!calculation) {
      alert('请先计算结算金额')
      return
    }

    if (!confirm(`确认退租？应退押金金额: ¥${calculation.refund_amount}`)) {
      return
    }

    loading = true
    try {
      const result = await postData('/contracts/settle', {
        contract_id: contract.id,
        check_out_date: checkOutDate,
        damage_compensation: parseFloat(damageCompensation) || 0,
        remarks: remarks
      })
      if (result.error) {
        alert(result.error)
      } else {
        alert('退租结算完成！应退金额: ¥' + result.refund_amount)
        onSuccess()
      }
    } catch (e) {
      alert('退租失败: ' + e.message)
    } finally {
      loading = false
    }
  }
</script>

{#if contract}
  <div style="position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 3000;">
    <div style="background: white; border-radius: 12px; width: 90%; max-width: 550px; max-height: 90vh; overflow: hidden; display: flex; flex-direction: column;">
      <div style="padding: 20px 24px; border-bottom: 1px solid #eee; display: flex; align-items: center; justify-content: space-between;">
        <h2 style="margin: 0; font-size: 18px;">📤 办理退租</h2>
        <button on:click={onClose} style="background: none; border: none; font-size: 24px; cursor: pointer; color: #999;">×</button>
      </div>

      <div style="flex: 1; overflow-y: auto; padding: 24px;">
        <div style="background: #fff3cd; padding: 12px 16px; border-radius: 8px; margin-bottom: 20px; font-size: 13px; color: #856404;">
          <div style="font-weight: 500; margin-bottom: 4px;">合同信息</div>
          <div>合同编号: {contract.contract_number}</div>
          <div>房间: {contract.room_number} | 租客: {contract.tenant_name}</div>
          <div>押金总额: ¥{contract.deposit_amount}</div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 16px;">
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">退房日期</label>
            <input 
              type="date" 
              bind:value={checkOutDate}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">损坏赔偿金额 (元)</label>
            <input 
              type="number" 
              bind:value={damageCompensation}
              placeholder="如有损坏请填写赔偿金额，没有则填0"
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">备注</label>
            <textarea 
              bind:value={remarks}
              placeholder="选填，记录退租相关说明"
              rows="3"
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box; font-family: inherit;"
            ></textarea>
          </div>

          <button 
            on:click={calculateSettlement}
            disabled={calculating}
            style="padding: 10px; background: #007bff; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px; font-weight: 500; opacity: {calculating ? 0.6 : 1};"
          >
            {calculating ? '计算中...' : '💰 计算应退押金'}
          </button>
        </div>

        {#if calculation}
          <div style="margin-top: 20px; background: #f8f9fa; padding: 20px; border-radius: 8px; border: 2px solid #28a745;">
            <h3 style="margin: 0 0 16px; font-size: 16px; color: #28a745;">📊 押金结算明细</h3>
            <div style="display: flex; flex-direction: column; gap: 8px; font-size: 14px;">
              <div style="display: flex; justify-content: space-between; padding-bottom: 8px; border-bottom: 1px dashed #ddd;">
                <span style="color: #666;">押金原额</span>
                <span style="font-weight: 500;">¥{calculation.deposit_amount}</span>
              </div>
              <div style="display: flex; justify-content: space-between; padding-bottom: 8px; border-bottom: 1px dashed #ddd;">
                <span style="color: #666;">未付账单欠费</span>
                <span style="color: #dc3545; font-weight: 500;">-¥{calculation.unpaid_bills}</span>
              </div>
              <div style="display: flex; justify-content: space-between; padding-bottom: 8px; border-bottom: 1px dashed #ddd;">
                <span style="color: #666;">损坏赔偿</span>
                <span style="color: #dc3545; font-weight: 500;">-¥{calculation.damage_compensation}</span>
              </div>
              <div style="display: flex; justify-content: space-between; padding-bottom: 8px; border-bottom: 1px dashed #ddd;">
                <span style="color: #666;">租客承担维修费</span>
                <span style="color: #dc3545; font-weight: 500;">-¥{calculation.repair_costs}</span>
              </div>
              <div style="display: flex; justify-content: space-between; padding-top: 8px;">
                <span style="font-weight: 500; font-size: 15px;">应退金额</span>
                <span style="color: #28a745; font-weight: bold; font-size: 20px;">¥{calculation.refund_amount}</span>
              </div>
            </div>
          </div>
        {/if}
      </div>

      <div style="padding: 16px 24px; border-top: 1px solid #eee; display: flex; gap: 12px;">
        <button 
          on:click={onClose}
          style="flex: 1; padding: 10px; background: #f0f0f0; color: #333; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;"
        >
          取消
        </button>
        <button 
          on:click={handleSubmit}
          disabled={loading || !calculation}
          style="flex: 1; padding: 10px; background: #dc3545; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px; font-weight: 500; opacity: {loading || !calculation ? 0.6 : 1};"
        >
          {loading ? '办理中...' : '确认退租'}
        </button>
      </div>
    </div>
  </div>
{/if}
