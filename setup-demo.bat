@echo off
REM Demo data setup script for Dave

echo Resetting database...
echo y | dave.exe reset

echo.
echo Adding demo debts...
dave.exe add "Credit Card" 5000 18.5 150
dave.exe add "Car Loan" 15000 5.5 350
dave.exe add "Student Loan" 25000 4.2 200
dave.exe add "Personal Loan" 3500 12.9 120

echo.
echo Setting snowball amount...
dave.exe snowball 500

echo.
echo Making some sample payments...
dave.exe pay "Credit Card" 500
dave.exe pay "Personal Loan" 300

echo.
echo Demo data setup complete!
echo.
echo Running dave to show the table...
echo.
dave.exe
