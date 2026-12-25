@echo off
cd /d "%~dp0"
python -B study.py --focus
if errorlevel 1 pause
