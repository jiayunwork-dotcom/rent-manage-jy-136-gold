<script>
  import { onMount } from 'svelte'
  import { fetchData } from '../api.js'

  let stats = null
  let monthlyData = []

  onMount(async () => {
    stats = await fetchData('/statistics')
    monthlyData = await fetchData('/monthly-stats')
  })
</script>

<div>
  <h1 style="margin-bottom: 30px; color: #2c3e50;">收支统计</h1>

  {#if stats}
    <div style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; margin-bottom: 30px;">
      <div style="background: white; padding: 25px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">总收入</div>
        <div style="font-size: 32px; font-weight: bold; color: #28a745;">¥{stats.total_income.toFixed(2)}</div>
      </div>
      <div style="background: white; padding: 25px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">总支出</div>
        <div style="font-size: 32px; font-weight: bold; color: #dc3545;">¥{stats.total_expenses.toFixed(2)}</div>
      </div>
      <div style="background: white; padding: 25px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">净收益</div>
        <div style="font-size: 32px; font-weight: bold; color: {stats.net_income >= 0 ? '#007bff' : '#dc3545'};">¥{stats.net_income.toFixed(2)}</div>
      </div>
      <div style="background: white; padding: 25px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">平均租金</div>
        <div style="font-size: 32px; font-weight: bold; color: #6f42c1;">¥{stats.average_rent.toFixed(2)}</div>
      </div>
    </div>

    <div style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; margin-bottom: 30px;">
      <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">总房间数</div>
        <div style="font-size: 28px; font-weight: bold; color: #2c3e50;">{stats.total_rooms}</div>
      </div>
      <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">已出租</div>
        <div style="font-size: 28px; font-weight: bold; color: #28a745;">{stats.rented_rooms}</div>
      </div>
      <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">空置</div>
        <div style="font-size: 28px; font-weight: bold; color: #ffc107;">{stats.vacant_rooms}</div>
      </div>
      <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="font-size: 14px; color: #666; margin-bottom: 8px;">空置率</div>
        <div style="font-size: 28px; font-weight: bold; color: #fd7e14;">{stats.vacancy_rate.toFixed(1)}%</div>
      </div>
    </div>

    <div style="background: white; padding: 25px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
      <h3 style="margin-bottom: 20px;">月度收支趋势</h3>
      <div style="display: flex; flex-direction: column; gap: 10px;">
        {#each monthlyData as data}
          <div style="display: flex; align-items: center; gap: 20px;">
            <div style="width: 80px; font-weight: 500;">{data.month}</div>
            <div style="flex: 1; display: flex; gap: 10px; align-items: center;">
              <div style="flex: 1; height: 24px; background: #e9ecef; border-radius: 4px; position: relative; overflow: hidden;">
                <div style="position: absolute; left: 0; top: 0; height: 100%; background: #28a745; width: {Math.min(data.income / 10000 * 100, 100)}%; border-radius: 4px;"></div>
              </div>
              <div style="width: 100px; text-align: right; color: #28a745;">收入: ¥{data.income.toFixed(0)}</div>
            </div>
            <div style="flex: 1; display: flex; gap: 10px; align-items: center;">
              <div style="flex: 1; height: 24px; background: #e9ecef; border-radius: 4px; position: relative; overflow: hidden;">
                <div style="position: absolute; left: 0; top: 0; height: 100%; background: #dc3545; width: {Math.min(data.expense / 5000 * 100, 100)}%; border-radius: 4px;"></div>
              </div>
              <div style="width: 100px; text-align: right; color: #dc3545;">支出: ¥{data.expense.toFixed(0)}</div>
            </div>
          </div>
        {/each}
      </div>
    </div>
  {:else}
    <div style="text-align: center; padding: 40px; color: #666;">加载中...</div>
  {/if}
</div>
