package main

type PIDController struct {
	Kp         float64 // 比例系数
	Ki         float64 // 积分系数
	Kd         float64 // 微分系数
	setpoint   float64 // 目标值
	integral   float64 // 积分项
	derivative float64 // 微分项
	lastError  float64
}

func NewPIDController(Kp, Ki, Kd, integral, lastError float64) *PIDController {
	return &PIDController{
		Kp:         Kp,
		Ki:         Ki,
		Kd:         Kd,
		setpoint:   0,
		integral:   integral,
		derivative: 0,
		lastError:  lastError,
	}
}

func (pid *PIDController) SetSetpoint(setpoint float64) {
	if setpoint != pid.setpoint {
		pid.setpoint = setpoint
	}
}

func (pid *PIDController) GetSetpoint() float64 {
	return pid.setpoint
}

func (pid *PIDController) SetGains(Kp, Ki, Kd float64) {
	pid.Kp = Kp
	pid.Ki = Ki
	pid.Kd = Kd
}

func (pid *PIDController) GetGains() (Kp, Ki, Kd float64) {
	return pid.Kp, pid.Ki, pid.Kd
}

func (pid *PIDController) Compute(currentValue float64) float64 {
	errValue := pid.setpoint - currentValue
	pid.integral += errValue
	pid.derivative = errValue - pid.lastError
	pid.lastError = errValue

	// 计算输出
	output := pid.Kp*errValue + pid.Ki*pid.integral + pid.Kd*pid.derivative

	return output
}

func (pid *PIDController) GetIntegral() float64 {
	return pid.integral
}

func (pid *PIDController) GetLastError() float64 {
	return pid.lastError
}

