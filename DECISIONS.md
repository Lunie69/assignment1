Task 1 — Library
I used a map with string keys to store books because each book has a unique identifier. This makes it easy to find a book when issuing or returning it. I added a Boolean field IsBorrowed to track whether a book is borrowed. The methods return a Boolean value to indicate whether the operation was successful. 

Task 2 — Shapes
I created a Shape interface with Area() and Perimeter() methods. This allows different shapes to use the same methods, even if they are calculated differently. I used a Shape slice to store different shape objects and processed them in a single loop. To calculate the area of a triangle, I used Heron’s formula. 

Task 3 — Company
I created an Employee interface so that different types of employees could provide their data. I used the FullTimeEmployee and PartTimeEmployee structures because they have different salary information. I stored employee data in a map, using their ID as the key. This simplifies data organization and employee search. 

Task 4 — Bank
I used the BankAccount structure to store the account number, owner data, balance, and transaction history. To describe transactions, I used a slice of strings. The Deposit and Withdraw methods return a bool value indicating whether the operation was successful. I also added a check to exclude negative amounts and withdrawals that exceed the available balance.

Self-analysis and code review
When completing this task, I used ChatGPT as a code review tool. This helped me analyze the code, identify possible improvements, and understand potential issues. Thanks to the feedback, I was able to improve the code’s readability, check the data input validation, and ensure that the program correctly handles failed operations. After making the changes, I also tested the main functions. This process helped me better understand my code and improve its quality.