### Need to select customer_id, customer_name, customer_spend
Have id and name in 'customers' so I will start from that table. Than I will join 'orders' on customer_id to get order_id and than I will join order_items to get quantity and price_cents to get total spend of customer.

#### Also will use aggregate function and group by customer_id cause 1 customer has >= 1 orders
So group by customer_id, and SUM for total spend. Need also to add order by total spend and by customer_id. And also to add aliases.

Result:
```
 customer_id | name  | spend_cents
-------------+-------+-------------
           1 | Alice |       10500
           3 | Carol |        5450
           2 | Bob   |        3800
           4 | Dave  |        2350
           5 | Eve   |         800
```