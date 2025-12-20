#!/bin/bash
# Demo data setup script for Dave

echo "Resetting database..."
echo "yes" | ./dave reset

echo ""
echo "Adding demo debts..."
./dave add "Credit Card" 5000 18.5 150
./dave add "Car Loan" 15000 5.5 350
./dave add "Student Loan" 25000 4.2 200
./dave add "Personal Loan" 3500 12.9 120

echo ""
echo "Setting snowball amount..."
./dave snowball 500

echo ""
echo "Making some sample payments..."
./dave pay "Credit Card" 500
./dave pay "Personal Loan" 300

echo ""
echo "Demo data setup complete!"
echo ""
echo "Running dave to show the table..."
echo ""
./dave
