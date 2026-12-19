# GatewayIspLoadInfoV2VO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DslThroughputDetection** | Pointer to **bool** | Whether DSL WAN throughput detection is supported. | [optional] 
**IspInfo** | Pointer to [**IspInfoV2VO**](IspInfoV2VO.md) | Isp info. | [optional] 
**LteThroughputDetection** | Pointer to **bool** | Whether LTE WAN throughput detection is supported. | [optional] 
**Mac** | Pointer to **string** | Gateway MAC. | [optional] 
**Name** | Pointer to **string** | Gateway name. | [optional] 
**SpeedTestLimit** | Pointer to **int64** | The limited bandwidth of the gateway speed test. | [optional] 
**Status** | Pointer to **int32** | Gateway status, should be a value as follows:-1 : disconnected1 : active0 : backup gateway under multiple gateways | [optional] 
**SupportSpeedTest** | Pointer to **bool** | Whether speed measurement is supported. | [optional] 
**ThroughputDetection** | Pointer to **bool** | Whether throughput detection is supported. | [optional] 
**UsbThroughputDetection** | Pointer to **bool** | Whether USB WAN throughput detection is supported. | [optional] 
**VirtualWanThroughputDetection** | Pointer to **bool** | Whether virtual WAN throughput detection is supported. | [optional] 
**VirtualWanUptime** | Pointer to **bool** | Whether virtual WAN uptime detection is supported. | [optional] 
**WanUptime** | Pointer to **bool** | Whether WAN uptime detection is supported. | [optional] 

## Methods

### NewGatewayIspLoadInfoV2VO

`func NewGatewayIspLoadInfoV2VO() *GatewayIspLoadInfoV2VO`

NewGatewayIspLoadInfoV2VO instantiates a new GatewayIspLoadInfoV2VO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayIspLoadInfoV2VOWithDefaults

`func NewGatewayIspLoadInfoV2VOWithDefaults() *GatewayIspLoadInfoV2VO`

NewGatewayIspLoadInfoV2VOWithDefaults instantiates a new GatewayIspLoadInfoV2VO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDslThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) GetDslThroughputDetection() bool`

GetDslThroughputDetection returns the DslThroughputDetection field if non-nil, zero value otherwise.

### GetDslThroughputDetectionOk

`func (o *GatewayIspLoadInfoV2VO) GetDslThroughputDetectionOk() (*bool, bool)`

GetDslThroughputDetectionOk returns a tuple with the DslThroughputDetection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDslThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) SetDslThroughputDetection(v bool)`

SetDslThroughputDetection sets DslThroughputDetection field to given value.

### HasDslThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) HasDslThroughputDetection() bool`

HasDslThroughputDetection returns a boolean if a field has been set.

### GetIspInfo

`func (o *GatewayIspLoadInfoV2VO) GetIspInfo() IspInfoV2VO`

GetIspInfo returns the IspInfo field if non-nil, zero value otherwise.

### GetIspInfoOk

`func (o *GatewayIspLoadInfoV2VO) GetIspInfoOk() (*IspInfoV2VO, bool)`

GetIspInfoOk returns a tuple with the IspInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIspInfo

`func (o *GatewayIspLoadInfoV2VO) SetIspInfo(v IspInfoV2VO)`

SetIspInfo sets IspInfo field to given value.

### HasIspInfo

`func (o *GatewayIspLoadInfoV2VO) HasIspInfo() bool`

HasIspInfo returns a boolean if a field has been set.

### GetLteThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) GetLteThroughputDetection() bool`

GetLteThroughputDetection returns the LteThroughputDetection field if non-nil, zero value otherwise.

### GetLteThroughputDetectionOk

`func (o *GatewayIspLoadInfoV2VO) GetLteThroughputDetectionOk() (*bool, bool)`

GetLteThroughputDetectionOk returns a tuple with the LteThroughputDetection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLteThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) SetLteThroughputDetection(v bool)`

SetLteThroughputDetection sets LteThroughputDetection field to given value.

### HasLteThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) HasLteThroughputDetection() bool`

HasLteThroughputDetection returns a boolean if a field has been set.

### GetMac

`func (o *GatewayIspLoadInfoV2VO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *GatewayIspLoadInfoV2VO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *GatewayIspLoadInfoV2VO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *GatewayIspLoadInfoV2VO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetName

`func (o *GatewayIspLoadInfoV2VO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GatewayIspLoadInfoV2VO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GatewayIspLoadInfoV2VO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GatewayIspLoadInfoV2VO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSpeedTestLimit

`func (o *GatewayIspLoadInfoV2VO) GetSpeedTestLimit() int64`

GetSpeedTestLimit returns the SpeedTestLimit field if non-nil, zero value otherwise.

### GetSpeedTestLimitOk

`func (o *GatewayIspLoadInfoV2VO) GetSpeedTestLimitOk() (*int64, bool)`

GetSpeedTestLimitOk returns a tuple with the SpeedTestLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeedTestLimit

`func (o *GatewayIspLoadInfoV2VO) SetSpeedTestLimit(v int64)`

SetSpeedTestLimit sets SpeedTestLimit field to given value.

### HasSpeedTestLimit

`func (o *GatewayIspLoadInfoV2VO) HasSpeedTestLimit() bool`

HasSpeedTestLimit returns a boolean if a field has been set.

### GetStatus

`func (o *GatewayIspLoadInfoV2VO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GatewayIspLoadInfoV2VO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GatewayIspLoadInfoV2VO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GatewayIspLoadInfoV2VO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSupportSpeedTest

`func (o *GatewayIspLoadInfoV2VO) GetSupportSpeedTest() bool`

GetSupportSpeedTest returns the SupportSpeedTest field if non-nil, zero value otherwise.

### GetSupportSpeedTestOk

`func (o *GatewayIspLoadInfoV2VO) GetSupportSpeedTestOk() (*bool, bool)`

GetSupportSpeedTestOk returns a tuple with the SupportSpeedTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSpeedTest

`func (o *GatewayIspLoadInfoV2VO) SetSupportSpeedTest(v bool)`

SetSupportSpeedTest sets SupportSpeedTest field to given value.

### HasSupportSpeedTest

`func (o *GatewayIspLoadInfoV2VO) HasSupportSpeedTest() bool`

HasSupportSpeedTest returns a boolean if a field has been set.

### GetThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) GetThroughputDetection() bool`

GetThroughputDetection returns the ThroughputDetection field if non-nil, zero value otherwise.

### GetThroughputDetectionOk

`func (o *GatewayIspLoadInfoV2VO) GetThroughputDetectionOk() (*bool, bool)`

GetThroughputDetectionOk returns a tuple with the ThroughputDetection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) SetThroughputDetection(v bool)`

SetThroughputDetection sets ThroughputDetection field to given value.

### HasThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) HasThroughputDetection() bool`

HasThroughputDetection returns a boolean if a field has been set.

### GetUsbThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) GetUsbThroughputDetection() bool`

GetUsbThroughputDetection returns the UsbThroughputDetection field if non-nil, zero value otherwise.

### GetUsbThroughputDetectionOk

`func (o *GatewayIspLoadInfoV2VO) GetUsbThroughputDetectionOk() (*bool, bool)`

GetUsbThroughputDetectionOk returns a tuple with the UsbThroughputDetection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsbThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) SetUsbThroughputDetection(v bool)`

SetUsbThroughputDetection sets UsbThroughputDetection field to given value.

### HasUsbThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) HasUsbThroughputDetection() bool`

HasUsbThroughputDetection returns a boolean if a field has been set.

### GetVirtualWanThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) GetVirtualWanThroughputDetection() bool`

GetVirtualWanThroughputDetection returns the VirtualWanThroughputDetection field if non-nil, zero value otherwise.

### GetVirtualWanThroughputDetectionOk

`func (o *GatewayIspLoadInfoV2VO) GetVirtualWanThroughputDetectionOk() (*bool, bool)`

GetVirtualWanThroughputDetectionOk returns a tuple with the VirtualWanThroughputDetection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVirtualWanThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) SetVirtualWanThroughputDetection(v bool)`

SetVirtualWanThroughputDetection sets VirtualWanThroughputDetection field to given value.

### HasVirtualWanThroughputDetection

`func (o *GatewayIspLoadInfoV2VO) HasVirtualWanThroughputDetection() bool`

HasVirtualWanThroughputDetection returns a boolean if a field has been set.

### GetVirtualWanUptime

`func (o *GatewayIspLoadInfoV2VO) GetVirtualWanUptime() bool`

GetVirtualWanUptime returns the VirtualWanUptime field if non-nil, zero value otherwise.

### GetVirtualWanUptimeOk

`func (o *GatewayIspLoadInfoV2VO) GetVirtualWanUptimeOk() (*bool, bool)`

GetVirtualWanUptimeOk returns a tuple with the VirtualWanUptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVirtualWanUptime

`func (o *GatewayIspLoadInfoV2VO) SetVirtualWanUptime(v bool)`

SetVirtualWanUptime sets VirtualWanUptime field to given value.

### HasVirtualWanUptime

`func (o *GatewayIspLoadInfoV2VO) HasVirtualWanUptime() bool`

HasVirtualWanUptime returns a boolean if a field has been set.

### GetWanUptime

`func (o *GatewayIspLoadInfoV2VO) GetWanUptime() bool`

GetWanUptime returns the WanUptime field if non-nil, zero value otherwise.

### GetWanUptimeOk

`func (o *GatewayIspLoadInfoV2VO) GetWanUptimeOk() (*bool, bool)`

GetWanUptimeOk returns a tuple with the WanUptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanUptime

`func (o *GatewayIspLoadInfoV2VO) SetWanUptime(v bool)`

SetWanUptime sets WanUptime field to given value.

### HasWanUptime

`func (o *GatewayIspLoadInfoV2VO) HasWanUptime() bool`

HasWanUptime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


