# OpenApiPortClientBrief

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthStatus** | Pointer to **int32** | 0: CONNECTED; 1: PENDING; 2: AUTHORIZED; 3: AUTH-FREE. | [optional] 
**Guest** | Pointer to **bool** | Whether this is a guest client. | [optional] 
**Ip** | Pointer to **string** | Client IP address. | [optional] 
**LagId** | Pointer to **int32** | Positive LAG ID, or null for a physical-port client. | [optional] 
**Mac** | Pointer to **string** | Client MAC address. | [optional] 
**Manager** | Pointer to **bool** | Whether this client is the current management endpoint. | [optional] 
**Model** | Pointer to **string** | Client model. | [optional] 
**Name** | Pointer to **string** | Client name. | [optional] 
**OsName** | Pointer to **string** | Client operating system. | [optional] 
**Port** | Pointer to **int32** | Raw reported port. May be null or a logical port number for a LAG. | [optional] 
**RtRxRate** | Pointer to **int64** | Client downlink rate in bit/s. | [optional] 
**RtTxRate** | Pointer to **int64** | Client uplink rate in bit/s. | [optional] 
**Ssid** | Pointer to **string** | Null for wired clients. | [optional] 
**Type** | Pointer to **string** | Client device type, with legacy types mapped to current names. | [optional] 
**Vendor** | Pointer to **string** | Client vendor. | [optional] 
**Wireless** | Pointer to **bool** | False for clients returned by this interface. | [optional] 

## Methods

### NewOpenApiPortClientBrief

`func NewOpenApiPortClientBrief() *OpenApiPortClientBrief`

NewOpenApiPortClientBrief instantiates a new OpenApiPortClientBrief object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenApiPortClientBriefWithDefaults

`func NewOpenApiPortClientBriefWithDefaults() *OpenApiPortClientBrief`

NewOpenApiPortClientBriefWithDefaults instantiates a new OpenApiPortClientBrief object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthStatus

`func (o *OpenApiPortClientBrief) GetAuthStatus() int32`

GetAuthStatus returns the AuthStatus field if non-nil, zero value otherwise.

### GetAuthStatusOk

`func (o *OpenApiPortClientBrief) GetAuthStatusOk() (*int32, bool)`

GetAuthStatusOk returns a tuple with the AuthStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthStatus

`func (o *OpenApiPortClientBrief) SetAuthStatus(v int32)`

SetAuthStatus sets AuthStatus field to given value.

### HasAuthStatus

`func (o *OpenApiPortClientBrief) HasAuthStatus() bool`

HasAuthStatus returns a boolean if a field has been set.

### GetGuest

`func (o *OpenApiPortClientBrief) GetGuest() bool`

GetGuest returns the Guest field if non-nil, zero value otherwise.

### GetGuestOk

`func (o *OpenApiPortClientBrief) GetGuestOk() (*bool, bool)`

GetGuestOk returns a tuple with the Guest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuest

`func (o *OpenApiPortClientBrief) SetGuest(v bool)`

SetGuest sets Guest field to given value.

### HasGuest

`func (o *OpenApiPortClientBrief) HasGuest() bool`

HasGuest returns a boolean if a field has been set.

### GetIp

`func (o *OpenApiPortClientBrief) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *OpenApiPortClientBrief) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *OpenApiPortClientBrief) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *OpenApiPortClientBrief) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetLagId

`func (o *OpenApiPortClientBrief) GetLagId() int32`

GetLagId returns the LagId field if non-nil, zero value otherwise.

### GetLagIdOk

`func (o *OpenApiPortClientBrief) GetLagIdOk() (*int32, bool)`

GetLagIdOk returns a tuple with the LagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagId

`func (o *OpenApiPortClientBrief) SetLagId(v int32)`

SetLagId sets LagId field to given value.

### HasLagId

`func (o *OpenApiPortClientBrief) HasLagId() bool`

HasLagId returns a boolean if a field has been set.

### GetMac

`func (o *OpenApiPortClientBrief) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *OpenApiPortClientBrief) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *OpenApiPortClientBrief) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *OpenApiPortClientBrief) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetManager

`func (o *OpenApiPortClientBrief) GetManager() bool`

GetManager returns the Manager field if non-nil, zero value otherwise.

### GetManagerOk

`func (o *OpenApiPortClientBrief) GetManagerOk() (*bool, bool)`

GetManagerOk returns a tuple with the Manager field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManager

`func (o *OpenApiPortClientBrief) SetManager(v bool)`

SetManager sets Manager field to given value.

### HasManager

`func (o *OpenApiPortClientBrief) HasManager() bool`

HasManager returns a boolean if a field has been set.

### GetModel

`func (o *OpenApiPortClientBrief) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OpenApiPortClientBrief) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OpenApiPortClientBrief) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *OpenApiPortClientBrief) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetName

`func (o *OpenApiPortClientBrief) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpenApiPortClientBrief) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpenApiPortClientBrief) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OpenApiPortClientBrief) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOsName

`func (o *OpenApiPortClientBrief) GetOsName() string`

GetOsName returns the OsName field if non-nil, zero value otherwise.

### GetOsNameOk

`func (o *OpenApiPortClientBrief) GetOsNameOk() (*string, bool)`

GetOsNameOk returns a tuple with the OsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsName

`func (o *OpenApiPortClientBrief) SetOsName(v string)`

SetOsName sets OsName field to given value.

### HasOsName

`func (o *OpenApiPortClientBrief) HasOsName() bool`

HasOsName returns a boolean if a field has been set.

### GetPort

`func (o *OpenApiPortClientBrief) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OpenApiPortClientBrief) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OpenApiPortClientBrief) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OpenApiPortClientBrief) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetRtRxRate

`func (o *OpenApiPortClientBrief) GetRtRxRate() int64`

GetRtRxRate returns the RtRxRate field if non-nil, zero value otherwise.

### GetRtRxRateOk

`func (o *OpenApiPortClientBrief) GetRtRxRateOk() (*int64, bool)`

GetRtRxRateOk returns a tuple with the RtRxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRtRxRate

`func (o *OpenApiPortClientBrief) SetRtRxRate(v int64)`

SetRtRxRate sets RtRxRate field to given value.

### HasRtRxRate

`func (o *OpenApiPortClientBrief) HasRtRxRate() bool`

HasRtRxRate returns a boolean if a field has been set.

### GetRtTxRate

`func (o *OpenApiPortClientBrief) GetRtTxRate() int64`

GetRtTxRate returns the RtTxRate field if non-nil, zero value otherwise.

### GetRtTxRateOk

`func (o *OpenApiPortClientBrief) GetRtTxRateOk() (*int64, bool)`

GetRtTxRateOk returns a tuple with the RtTxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRtTxRate

`func (o *OpenApiPortClientBrief) SetRtTxRate(v int64)`

SetRtTxRate sets RtTxRate field to given value.

### HasRtTxRate

`func (o *OpenApiPortClientBrief) HasRtTxRate() bool`

HasRtTxRate returns a boolean if a field has been set.

### GetSsid

`func (o *OpenApiPortClientBrief) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *OpenApiPortClientBrief) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *OpenApiPortClientBrief) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *OpenApiPortClientBrief) HasSsid() bool`

HasSsid returns a boolean if a field has been set.

### GetType

`func (o *OpenApiPortClientBrief) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenApiPortClientBrief) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenApiPortClientBrief) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *OpenApiPortClientBrief) HasType() bool`

HasType returns a boolean if a field has been set.

### GetVendor

`func (o *OpenApiPortClientBrief) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *OpenApiPortClientBrief) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *OpenApiPortClientBrief) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *OpenApiPortClientBrief) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetWireless

`func (o *OpenApiPortClientBrief) GetWireless() bool`

GetWireless returns the Wireless field if non-nil, zero value otherwise.

### GetWirelessOk

`func (o *OpenApiPortClientBrief) GetWirelessOk() (*bool, bool)`

GetWirelessOk returns a tuple with the Wireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireless

`func (o *OpenApiPortClientBrief) SetWireless(v bool)`

SetWireless sets Wireless field to given value.

### HasWireless

`func (o *OpenApiPortClientBrief) HasWireless() bool`

HasWireless returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


