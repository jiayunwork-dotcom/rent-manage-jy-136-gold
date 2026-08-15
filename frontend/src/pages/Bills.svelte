<script>
  import { onMount } from 'svelte'
  import { fetchData, postData } from '../api.js'

  let bills = []
  let statusFilter = ''
  let showPayModal = false
  let selectedBill = null
  let paymentAmount = 0
  let generatingBills = false

  const statusColors = {
    pending: { bg: '#fff3cd', text: '#856404', label: '待支付' },
    paid: { bg: '#d4edda', text: '#155724', label: '已支付' },
    overdue: { bg: '#f8d7da', text: '#721c24', label: '逾期' },
    partial_paid: { bg: '#cce5ff', text: '#004085', label: '部分支付' }
  }

  onMount(async () => {
    bills = await fetchData('/bills')
  })

  async function filterByStatus(status) {
    statusFilter = status
    if (status) {
      bills = await fetchData(`/bills?status=${status}`)
    } else {
      bills = await fetchData('/bills')
    }
  }

  function openPayModal(bill) {
    selectedBill = bill
    paymentAmount = bill.total_amount - bill.paid_amount
    showPayModal = true
  }

  async function submitPayment() {
    await postData(`/bills/${selectedBill.id}/pay`, {
      amount: paymentAmount,
      payment_method: '现金',
      payment_note: ''
    })
    bills = await fetchData('/bills')
    showPayModal = false
    selectedBill = null
  }

  async function markAllPaid() {
    const pendingBills = bills.filter(b => b.status !== 'paid')
    for (const bill of pendingBills) {
      await postData(`/bills/${bill.id}/pay`, {
        amount: bill.total_amount - bill.paid_amount,
        payment_method: '批量支付'
      })
    }
    bills = await fetchData('/bills')
  }

  async function batchGenerateBills() {
    if (!confirm('确认要为所有生效中的合同生成下一期账单吗？')) {
      return
    }
    generatingBills = true
    try {
      const result = await postData('/bills/batch-generate', {})
      alert(`生成完成！共生成 ${result.generated_count} 张账单`)
      bills = await fetchData('/bills')
    } catch (e) {
      alert('生成失败: ' + e.message)
    } finally {
      generatingBills = false
    }
  }
</script>

<div>
  <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 30px;">
    <h1 style="color: #2c3e50;">账单管理</h1>
    <div style="display: flex; gap: 10px;">
      <button 
        on:click={batchGenerateBills}
        disabled={generatingBills}
        style="padding: 10px 20px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; opacity: {generatingBills ? 0.6 : 1};"
      >
        {generatingBills ? '生成中...' : '📋 批量生成本期账单'}
      </button>
      <button 
        on:click={markAllPaid}
        style="padding: 10px 20px; background: #28a745; color: white; border: none; border-radius: 4px; cursor: pointer;"
      >
        批量标记已支付
      </button>
    </div>
  </div>

  <div style="display: flex; gap: 10px; margin-bottom: 20px;">
    {#each ['', 'pending', 'paid', 'overdue', 'partial_paid'] as status}
      <button 
        on:click={() => filterByStatus(status)}
        style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === status ? '#007bff' : 'white'}; color: {statusFilter === status ? 'white' : '#333'};"
      >
        {status === '' ? '全部' : statusColors[status].label}
      </button>
    {/each}
  </div>

  <div style="background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
    <table style="width: 100%; border-collapse: collapse;">
      <thead>
        <tr style="background: #f8f9fa;">
          <th style="padding: 15px; text-align: left;">账单编号</th>
          <th style="padding: 15px; text-align: left;">房间</th>
          <th style="padding: 15px; text-align: left;">租客</th>
          <th style="padding: 15px; text-align: left;">账期</th>
          <th style="padding: 15px; text-align: left;">租金</th>
          <th style="padding: 15px; text-align: left;">水电</th>
          <th style="padding: 15px; text-align: left;">总额</th>
          <th style="padding: 15px; text-align: left;">已付</th>
          <th style="padding: 15px; text-align: left;">状态</th>
          <th style="padding: 15px; text-align: left;">操作</th>
        </tr>
      </thead>
      <tbody>
        {#each bills as bill}
          <tr style="border-bottom: 1px solid #eee;">
            <td style="padding: 15px; font-weight: 500;">{bill.bill_number}</td>
            <td style="padding: 15px;">{bill.room_number}</td>
            <td style="padding: 15px;">{bill.tenant_name}</td>
            <td style="padding: 15px; font-size: 13px;">{bill.billing_period_start}<br>~ {bill.billing_period_end}</td>
            <td style="padding: 15px;">¥{bill.rent_amount}</td>
            <td style="padding: 15px;">¥{bill.water_amount + bill.electricity_amount}</td>
            <td style="padding: 15px; font-weight: 500;">¥{bill.total_amount}</td>
            <td style="padding: 15px;">¥{bill.paid_amount}</td>
            <td style="padding: 15px;">
              <span style="padding: 4px 12px; border-radius: 20px; font-size: 12px; background: {statusColors[bill.status].bg}; color: {statusColors[bill.status].text};">
                {statusColors[bill.status].label}
              </span>
              {#if bill.days_overdue > 0 && bill.status !== 'paid'}
                <br><small style="color: #dc3545;">逾期 {bill.days_overdue} 天</small>
              {/if}
            </td>
            <td style="padding: 15px;">
              {#if bill.status !== 'paid'}
                <button on:click={() => openPayModal(bill)} style="padding: 6px 12px; background: #28a745; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">
                  收款
                </button>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  {#if showPayModal}
    <div style="position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000;">
      <div style="background: white; padding: 30px; border-radius: 8px; width: 400px;">
        <h3 style="margin-bottom: 20px;">收款登记</h3>
        <div style="display: flex; flex-direction: column; gap: 15px;">
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">账单: {selectedBill.bill_number}</label>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">待收金额: ¥{selectedBill.total_amount - selectedBill.paid_amount}</label>
          </div>
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">收款金额</label>
            <input type="number" bind:value={paymentAmount} style="width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          <div style="display: flex; gap: 15px; margin-top: 10px;">
            <button on:click={() => showPayModal = false} style="flex: 1; padding: 10px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer;">取消</button>
            <button on:click={submitPayment} style="flex: 1; padding: 10px; background: #28a745; color: white; border: none; border-radius: 4px; cursor: pointer;">确认收款</button>
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>
