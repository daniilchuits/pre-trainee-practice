### Need to select month and revenue per month
We have quantity and price per unit in order_items and order_id
to join with 'orders' table to get the created_at of 'orders',
so we will start from 'order_items', may start from 'orders' as well.

#### We will need to select sum for every month cause there is more than 1 notes for each month
So we need to use aggregate function on created_at to summarize all the revenues for month.
Of course we need to select the revenue (qty*unit-price) and get the sum cause >= 1 note per month
For created_at we need to use date_trunc('', ...) so it will truncate created_at to the required precision.
Also as I need the date format to be 'YYYY-MM', I need to use TO_CHAR('') and make it to the right format.
At the end of the query we must add aliases for revenue and created_at

Result:
```
 year_month | revenue_cents
------------+---------------
 2025-01    |          5150
 2025-02    |          5450
 2025-03    |          5200
 2025-04    |          7100
```