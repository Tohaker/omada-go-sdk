# LogLevel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountModule** | Pointer to **string** | Log level of account module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**ClientModule** | Pointer to **string** | Log level of client module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**LogModule** | Pointer to **string** | Log level of log module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**ManagerModule** | Pointer to **string** | Log level of manager module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**MonitorModule** | Pointer to **string** | Log level of monitor module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**OtherModule** | Pointer to **string** | Log level of other module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**SystemModule** | Pointer to **string** | Log level of system module should be a value as follows: WARN; INFO; DEBUG | [optional] 
**Type** | Pointer to **string** | Log level type should be a value as follows: AUTO; CUSTOM | [optional] 

## Methods

### NewLogLevel

`func NewLogLevel() *LogLevel`

NewLogLevel instantiates a new LogLevel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLogLevelWithDefaults

`func NewLogLevelWithDefaults() *LogLevel`

NewLogLevelWithDefaults instantiates a new LogLevel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountModule

`func (o *LogLevel) GetAccountModule() string`

GetAccountModule returns the AccountModule field if non-nil, zero value otherwise.

### GetAccountModuleOk

`func (o *LogLevel) GetAccountModuleOk() (*string, bool)`

GetAccountModuleOk returns a tuple with the AccountModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountModule

`func (o *LogLevel) SetAccountModule(v string)`

SetAccountModule sets AccountModule field to given value.

### HasAccountModule

`func (o *LogLevel) HasAccountModule() bool`

HasAccountModule returns a boolean if a field has been set.

### GetClientModule

`func (o *LogLevel) GetClientModule() string`

GetClientModule returns the ClientModule field if non-nil, zero value otherwise.

### GetClientModuleOk

`func (o *LogLevel) GetClientModuleOk() (*string, bool)`

GetClientModuleOk returns a tuple with the ClientModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientModule

`func (o *LogLevel) SetClientModule(v string)`

SetClientModule sets ClientModule field to given value.

### HasClientModule

`func (o *LogLevel) HasClientModule() bool`

HasClientModule returns a boolean if a field has been set.

### GetLogModule

`func (o *LogLevel) GetLogModule() string`

GetLogModule returns the LogModule field if non-nil, zero value otherwise.

### GetLogModuleOk

`func (o *LogLevel) GetLogModuleOk() (*string, bool)`

GetLogModuleOk returns a tuple with the LogModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogModule

`func (o *LogLevel) SetLogModule(v string)`

SetLogModule sets LogModule field to given value.

### HasLogModule

`func (o *LogLevel) HasLogModule() bool`

HasLogModule returns a boolean if a field has been set.

### GetManagerModule

`func (o *LogLevel) GetManagerModule() string`

GetManagerModule returns the ManagerModule field if non-nil, zero value otherwise.

### GetManagerModuleOk

`func (o *LogLevel) GetManagerModuleOk() (*string, bool)`

GetManagerModuleOk returns a tuple with the ManagerModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManagerModule

`func (o *LogLevel) SetManagerModule(v string)`

SetManagerModule sets ManagerModule field to given value.

### HasManagerModule

`func (o *LogLevel) HasManagerModule() bool`

HasManagerModule returns a boolean if a field has been set.

### GetMonitorModule

`func (o *LogLevel) GetMonitorModule() string`

GetMonitorModule returns the MonitorModule field if non-nil, zero value otherwise.

### GetMonitorModuleOk

`func (o *LogLevel) GetMonitorModuleOk() (*string, bool)`

GetMonitorModuleOk returns a tuple with the MonitorModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorModule

`func (o *LogLevel) SetMonitorModule(v string)`

SetMonitorModule sets MonitorModule field to given value.

### HasMonitorModule

`func (o *LogLevel) HasMonitorModule() bool`

HasMonitorModule returns a boolean if a field has been set.

### GetOtherModule

`func (o *LogLevel) GetOtherModule() string`

GetOtherModule returns the OtherModule field if non-nil, zero value otherwise.

### GetOtherModuleOk

`func (o *LogLevel) GetOtherModuleOk() (*string, bool)`

GetOtherModuleOk returns a tuple with the OtherModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherModule

`func (o *LogLevel) SetOtherModule(v string)`

SetOtherModule sets OtherModule field to given value.

### HasOtherModule

`func (o *LogLevel) HasOtherModule() bool`

HasOtherModule returns a boolean if a field has been set.

### GetSystemModule

`func (o *LogLevel) GetSystemModule() string`

GetSystemModule returns the SystemModule field if non-nil, zero value otherwise.

### GetSystemModuleOk

`func (o *LogLevel) GetSystemModuleOk() (*string, bool)`

GetSystemModuleOk returns a tuple with the SystemModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemModule

`func (o *LogLevel) SetSystemModule(v string)`

SetSystemModule sets SystemModule field to given value.

### HasSystemModule

`func (o *LogLevel) HasSystemModule() bool`

HasSystemModule returns a boolean if a field has been set.

### GetType

`func (o *LogLevel) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LogLevel) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LogLevel) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *LogLevel) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


